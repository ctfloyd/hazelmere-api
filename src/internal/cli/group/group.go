package group

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/group"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_goal"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_snapshot"
	"github.com/ctfloyd/hazelmere-api/src/internal/database"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-api/src/internal/initialize"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_config"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"os"
	"strings"
	"text/tabwriter"
)

type services struct {
	client   *mongo.Client
	group    group.GroupService
	goal     group_goal.GroupGoalService
	snapshot group_snapshot.GroupSnapshotService
}

func open(ctx context.Context, configPath string) (*services, func(), error) {
	config := hz_config.NewConfigFromPath(configPath)
	if err := config.Read(); err != nil {
		return nil, nil, fmt.Errorf("failed to read config from %s: %w", configPath, err)
	}

	logger := hz_logger.NewZeroLogAdapater(hz_logger.LogLevelFromString(config.ValueOrPanic("log.level")))
	mon := monitor.New(logger)

	client, err := initialize.MongoClient(
		config.ValueOrPanic("mongo.connection.host"),
		config.ValueOrPanic("mongo.connection.username"),
		config.ValueOrPanic("mongo.connection.password"),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	factory := database.NewMongoFactory(client, database.MongoFactoryConfig{
		DatabaseName:                config.ValueOrPanic("mongo.database.name"),
		SnapshotCollectionName:      config.ValueOrPanic("mongo.database.collections.snapshot"),
		UserCollectionName:          config.ValueOrPanic("mongo.database.collections.user"),
		DeltaCollectionName:         config.ValueOrPanic("mongo.database.collections.delta"),
		GroupCollectionName:         config.ValueOrPanic("mongo.database.collections.group"),
		GroupSnapshotCollectionName: config.ValueOrPanic("mongo.database.collections.groupSnapshot"),
		GroupGoalCollectionName:     config.ValueOrPanic("mongo.database.collections.groupGoal"),
	})

	groupRepo := group.NewGroupRepository(factory.NewGroupCollection(), mon)
	snapshotRepo := group_snapshot.NewGroupSnapshotRepository(factory.NewGroupSnapshotCollection(), mon)
	goalRepo := group_goal.NewGroupGoalRepository(factory.NewGroupGoalCollection(), mon)

	s := &services{
		client:   client,
		group:    group.NewGroupService(mon, groupRepo, group.NewGroupValidator()),
		goal:     group_goal.NewGroupGoalService(mon, goalRepo, groupRepo, group_goal.NewGroupGoalValidator()),
		snapshot: group_snapshot.NewGroupSnapshotService(mon, snapshotRepo, groupRepo, group_snapshot.NewGroupSnapshotValidator()),
	}

	return s, func() { initialize.MongoCleanup(ctx, client) }, nil
}

func RunAdd(configPath string, args []string) error {
	flags := flag.NewFlagSet("group add", flag.ContinueOnError)
	name := flags.String("name", "", "group name as it appears on the hiscores")
	size := flags.Int("size", 0, "group size (2-5)")
	mode := flags.String("mode", string(api.GroupGameModeGroupIronman), "GROUP_IRONMAN or HARDCORE_GROUP_IRONMAN")
	theme := flags.String("theme", "", "free-form theme, used to flavour celebration messages")
	channel := flags.String("channel", "", "discord channel id for this group's updates")
	tracking := flags.String("tracking", string(api.TrackingStatusEnabled), "ENABLED or DISABLED")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*name) == "" || *size == 0 {
		return errors.New("both -name and -size are required")
	}

	ctx := context.Background()
	s, closer, err := open(ctx, configPath)
	if err != nil {
		return err
	}
	defer closer()

	created, err := s.group.CreateGroup(ctx, group.Group{
		Name:             *name,
		Size:             *size,
		GameMode:         group.GameModeFromValue(*mode),
		Theme:            *theme,
		DiscordChannelId: *channel,
		TrackingStatus:   group.TrackingStatusFromValue(*tracking),
	})
	if err != nil {
		return err
	}

	fmt.Printf("Tracking %s (size %d, %s)\n", created.Name, created.Size, created.GameMode)
	fmt.Printf("  id:      %s\n", created.Id)
	fmt.Printf("  channel: %s\n", created.DiscordChannelId)
	if created.Theme != "" {
		fmt.Printf("  theme:   %s\n", created.Theme)
	}

	return nil
}

func RunList(configPath string, args []string) error {
	ctx := context.Background()
	s, closer, err := open(ctx, configPath)
	if err != nil {
		return err
	}
	defer closer()

	groups, err := s.group.GetAllGroups(ctx)
	if err != nil {
		return err
	}

	if len(groups) == 0 {
		fmt.Println("No groups are tracked.")
		return nil
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tNAME\tSIZE\tMODE\tTRACKING\tRANK\tTHEME")

	for _, g := range groups {
		rank := "-"
		if latest, err := s.snapshot.GetLatestSnapshotForGroup(ctx, g.Id); err == nil {
			if latest.IsRanked() {
				rank = fmt.Sprintf("%d", latest.Rank)
			} else {
				rank = "unranked"
			}
		}

		fmt.Fprintf(writer, "%s\t%s\t%d\t%s\t%s\t%s\t%s\n",
			g.Id, g.Name, g.Size, g.GameMode, g.TrackingStatus, rank, g.Theme)
	}

	return writer.Flush()
}

func RunGoal(configPath string, args []string) error {
	flags := flag.NewFlagSet("group goal", flag.ContinueOnError)
	groupName := flags.String("group", "", "tracked group name")
	position := flags.Int("position", 0, "target a position on the hiscores")
	overtake := flags.String("overtake", "", "target another group by name")
	sequence := flags.Int("sequence", 0, "queue position; defaults to the back of the queue")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*groupName) == "" {
		return errors.New("-group is required")
	}
	if (*position == 0) == (*overtake == "") {
		return errors.New("give exactly one of -position or -overtake")
	}

	ctx := context.Background()
	s, closer, err := open(ctx, configPath)
	if err != nil {
		return err
	}
	defer closer()

	target, err := findGroupByName(ctx, s, *groupName)
	if err != nil {
		return err
	}

	goal := group_goal.GroupGoal{GroupId: target.Id, Sequence: *sequence}
	if *position > 0 {
		goal.Type = group_goal.GoalTypePosition
		goal.TargetRank = *position
	} else {
		goal.Type = group_goal.GoalTypeGroup
		goal.TargetGroupName = *overtake
	}

	created, err := s.goal.CreateGoal(ctx, goal)
	if err != nil {
		return err
	}

	fmt.Printf("Queued goal %s for %s at sequence %d\n", created.Id, target.Name, created.Sequence)

	return nil
}

func RunGoals(configPath string, args []string) error {
	flags := flag.NewFlagSet("group goals", flag.ContinueOnError)
	groupName := flags.String("group", "", "tracked group name")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*groupName) == "" {
		return errors.New("-group is required")
	}

	ctx := context.Background()
	s, closer, err := open(ctx, configPath)
	if err != nil {
		return err
	}
	defer closer()

	target, err := findGroupByName(ctx, s, *groupName)
	if err != nil {
		return err
	}

	goals, err := s.goal.GetGoalsForGroup(ctx, target.Id)
	if err != nil {
		return err
	}

	if len(goals) == 0 {
		fmt.Printf("%s has no goals.\n", target.Name)
		return nil
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "SEQ\tSTATUS\tTARGET\tSTART\tACHIEVED")
	for _, goal := range goals {
		apiGoal := goal.ToAPI()
		fmt.Fprintf(writer, "%d\t%s\t%s\t%s\t%s\n",
			goal.Sequence, goal.Status, apiGoal.Describe(),
			rankOrDash(goal.StartRank), rankOrDash(goal.AchievedRank))
	}

	return writer.Flush()
}

func findGroupByName(ctx context.Context, s *services, name string) (group.Group, error) {
	groups, err := s.group.GetAllGroups(ctx)
	if err != nil {
		return group.Group{}, err
	}

	matches := make([]group.Group, 0, len(groups))
	for _, g := range groups {
		if g.NameMatches(name) {
			matches = append(matches, g)
		}
	}

	switch len(matches) {
	case 0:
		return group.Group{}, fmt.Errorf("no tracked group named %q", name)
	case 1:
		return matches[0], nil
	default:
		return group.Group{}, fmt.Errorf("%q matches %d tracked groups; sizes differ", name, len(matches))
	}
}

func rankOrDash(rank int) string {
	if rank <= 0 {
		return "-"
	}

	return fmt.Sprintf("%d", rank)
}
