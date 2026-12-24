package serve

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/delta"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/group"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_goal"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_progress"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_snapshot"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/health"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/hiscore"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/snapshot"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/user"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/worker"
	"github.com/ctfloyd/hazelmere-api/src/internal/database"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/middleware"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-api/src/internal/initialize"
	"github.com/ctfloyd/hazelmere-api/src/internal/rest/handler"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_config"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_otel"
	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func Run(configPath string, args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	effectiveConfigPath, environment := resolveConfigPath(configPath)

	config := hz_config.NewConfigFromPath(effectiveConfigPath)
	if err := config.Read(); err != nil {
		return fmt.Errorf("failed to read config from %s: %w", effectiveConfigPath, err)
	}

	logger := hz_logger.NewZeroLogAdapater(hz_logger.LogLevelFromString(config.ValueOrPanic("log.level")))
	logger.InfoArgs(ctx, "Starting Hazelmere API server (environment: %s)", environment)

	otelCfg := hz_otel.Config{
		Enabled: config.BoolValueOrPanic("otel.enabled"),
	}
	if otelCfg.Enabled {
		otelCfg.ServiceName = config.ValueOrPanic("otel.serviceName")
		otelCfg.ServiceNamespace = config.ValueOrPanic("otel.serviceNamespace")
		otelCfg.Endpoint = config.ValueOrPanic("otel.endpoint")
		otelCfg.AuthHeader = config.ValueOrPanic("otel.authHeader")
		logger.Info(ctx, "OpenTelemetry enabled, exporting to Grafana")
	}
	otelShutdown, err := hz_otel.Init(ctx, otelCfg)
	if err != nil {
		return fmt.Errorf("failed to initialize OpenTelemetry: %w", err)
	}
	defer otelShutdown(ctx)

	mon := monitor.New(logger)

	router := initialize.InitRouter(logger)

	logger.Info(ctx, "Connecting to MongoDB")
	client, err := initialize.MongoClient(
		config.ValueOrPanic("mongo.connection.host"),
		config.ValueOrPanic("mongo.connection.username"),
		config.ValueOrPanic("mongo.connection.password"),
		mon.MongoCommandMonitor(),
	)
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}
	defer initialize.MongoCleanup(ctx, client)

	if err := initializeApp(ctx, mon, config, router, client, environment); err != nil {
		return err
	}

	logger.Info(ctx, "Listening on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}

func resolveConfigPath(explicitPath string) (configPath string, environment string) {
	env := os.Getenv("ENVIRONMENT")

	if explicitPath != "config/dev.json" {
		if env != "" {
			return explicitPath, env
		}
		return explicitPath, "custom"
	}

	switch env {
	case "prod", "production":
		return "config/prod.json", "production"
	default:
		return "config/dev.json", "development"
	}
}

func initializeApp(ctx context.Context, mon *monitor.Monitor, config *hz_config.Config, router *chi.Mux, client *mongo.Client, environment string) error {
	logger := mon.Logger()
	dbName := config.ValueOrPanic("mongo.database.name")

	f := database.NewMongoFactory(client, database.MongoFactoryConfig{
		DatabaseName:                dbName,
		SnapshotCollectionName:      config.ValueOrPanic("mongo.database.collections.snapshot"),
		UserCollectionName:          config.ValueOrPanic("mongo.database.collections.user"),
		DeltaCollectionName:         config.ValueOrPanic("mongo.database.collections.delta"),
		GroupCollectionName:         config.ValueOrPanic("mongo.database.collections.group"),
		GroupSnapshotCollectionName: config.ValueOrPanic("mongo.database.collections.groupSnapshot"),
		GroupGoalCollectionName:     config.ValueOrPanic("mongo.database.collections.groupGoal"),
	})

	userCollection := f.NewUserCollection()
	userRepo := user.NewUserRepository(userCollection, mon)
	userValidator := user.NewUserValidator()
	userService := user.NewUserService(mon, userRepo, userValidator)
	userHandler := handler.NewUserHandler(mon, userService)

	mon.Metrics().RegisterTrackedEntityGauge("user", userRepo.CountUsersWithTrackingEnabled)

	groupCollection := f.NewGroupCollection()
	groupRepo := group.NewGroupRepository(groupCollection, mon)
	groupValidator := group.NewGroupValidator()
	groupService := group.NewGroupService(mon, groupRepo, groupValidator)
	groupHandler := handler.NewGroupHandler(mon, groupService)

	groupSnapshotCollection := f.NewGroupSnapshotCollection()
	groupSnapshotRepo := group_snapshot.NewGroupSnapshotRepository(groupSnapshotCollection, mon)
	groupSnapshotValidator := group_snapshot.NewGroupSnapshotValidator()
	groupSnapshotService := group_snapshot.NewGroupSnapshotService(mon, groupSnapshotRepo, groupRepo, groupSnapshotValidator)

	groupGoalCollection := f.NewGroupGoalCollection()
	groupGoalRepo := group_goal.NewGroupGoalRepository(groupGoalCollection, mon)
	groupGoalValidator := group_goal.NewGroupGoalValidator()
	groupGoalService := group_goal.NewGroupGoalService(mon, groupGoalRepo, groupRepo, groupGoalValidator)
	groupGoalHandler := handler.NewGroupGoalHandler(mon, groupGoalService)

	groupProgressOrchestrator := group_progress.NewGroupProgressOrchestrator(mon, groupService, groupSnapshotService, groupGoalService)
	groupProgressHandler := handler.NewGroupProgressHandler(mon, groupProgressOrchestrator)

	groupSnapshotHandler := handler.NewGroupSnapshotHandler(mon, groupSnapshotService, groupProgressOrchestrator)

	deltaCollection := f.NewDeltaCollection()
	deltaRepo := delta.NewDeltaRepository(deltaCollection, mon)
	deltaCache := delta.NewDeltaCache()
	deltaService := delta.NewDeltaService(mon, deltaRepo, deltaCache, userRepo)
	deltaHandler := handler.NewDeltaHandler(mon, deltaService)

	snapshotCollection := f.NewSnapshotCollection()
	snapshotRepo := snapshot.NewSnapshotRepository(snapshotCollection, mon)
	snapshotValidator := snapshot.NewSnapshotValidator()
	snapshotService := snapshot.NewSnapshotService(mon, snapshotRepo, snapshotValidator, userRepo)

	txManager := database.NewTransactionManager(client, false)
	orchestrator := hiscore.NewHiscoreOrchestrator(mon, snapshotService, deltaService, txManager)

	snapshotHandler := handler.NewSnapshotHandler(mon, snapshotService, orchestrator)

	logger.Info(ctx, "Priming delta cache...")
	if err := deltaService.PrimeCache(ctx); err != nil {
		logger.ErrorArgs(ctx, "Failed to prime delta cache: %v", err)
	}

	workerClient := initialize.InitWorkerClient(logger, config)
	workerService := worker.NewWorkerService(mon, workerClient, snapshotService)
	workerHandler := handler.NewWorkerHandler(mon, workerService)

	healthService := health.NewService(client, dbName, environment)
	healthHandler := handler.NewHealthHandler(mon, healthService)

	authorizer := middleware.NewAuthorizer(
		config.BoolValueOrPanic("auth.enabled"),
		config.StringSliceValueOrPanic("auth.tokens"),
		mon,
	)

	logger.Info(ctx, "Registering routes")
	handlers := []handler.HazelmereHandler{healthHandler, snapshotHandler, userHandler, workerHandler, deltaHandler, groupHandler, groupSnapshotHandler, groupGoalHandler, groupProgressHandler}
	for i := 0; i < len(handlers); i++ {
		handlers[i].RegisterRoutes(router, handler.ApiVersionV1, authorizer)
	}

	return nil
}
