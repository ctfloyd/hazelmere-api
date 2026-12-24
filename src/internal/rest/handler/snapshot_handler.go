package handler

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/delta"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/hiscore"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/snapshot"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/middleware"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-api/src/internal/rest/service_error"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_handler"
	"github.com/go-chi/chi/v5"
	chiWare "github.com/go-chi/chi/v5/middleware"
)

type SnapshotHandler struct {
	monitor      *monitor.Monitor
	service      snapshot.SnapshotService
	orchestrator hiscore.HiscoreOrchestrator
}

func NewSnapshotHandler(mon *monitor.Monitor, service snapshot.SnapshotService, orchestrator hiscore.HiscoreOrchestrator) *SnapshotHandler {
	return &SnapshotHandler{mon, service, orchestrator}
}

func (sh *SnapshotHandler) RegisterRoutes(mux *chi.Mux, version ApiVersion, authorizer *middleware.Authorizer) {
	if version == ApiVersionV1 {
		mux.Group(func(r chi.Router) {
			r.Use(chiWare.Timeout(5000 * time.Millisecond))
			r.Get(fmt.Sprintf("/v1/snapshot/{userId:%s}/nearest/{timestamp}", hz_handler.RegexUuid), sh.GetSnapshotForUserNearestTimestamp)
			r.Post(fmt.Sprintf("/v1/snapshot/interval"), sh.GetSnapshotInterval)
			r.Post("/v1/summary/delta", sh.GetSnapshotWithDeltas)
			r.Group(func(secure chi.Router) {
				secure.Use(authorizer.Authorize)
				secure.Get(fmt.Sprintf("/v1/snapshot/{userId:%s}", hz_handler.RegexUuid), sh.GetAllSnapshotsForUser)
				secure.Post("/v1/snapshot", sh.CreateSnapshot)
				secure.Delete(fmt.Sprintf("/v1/snapshot/{id:%s}", hz_handler.RegexUuid), sh.DeleteSnapshot)
				secure.Patch(fmt.Sprintf("/v1/snapshot/{snapshotId:%s}/skill/{activityType}", hz_handler.RegexUuid), sh.UpdateSkill)
			})
		})
	}
}

func (sh *SnapshotHandler) GetSnapshotInterval(w http.ResponseWriter, r *http.Request) {
	ctx, span := sh.monitor.StartSpan(r.Context(), "SnapshotHandler.GetSnapshotInterval")
	defer span.End()

	var intervalRequest api.GetSnapshotIntervalRequest
	if ok := hz_handler.ReadBody(w, r, &intervalRequest); !ok {
		return
	}

	sh.monitor.Logger().InfoArgs(ctx, "Getting snapshot interval: %v", intervalRequest)
	result, err := sh.service.GetSnapshotInterval(ctx, intervalRequest.UserId, intervalRequest.StartTime, intervalRequest.EndTime, intervalRequest.AggregationWindow)
	if err != nil {
		if errors.Is(err, snapshot.ErrInvalidIntervalRequest) || errors.Is(err, snapshot.ErrInvalidAggregationWindow) {
			sh.monitor.Logger().WarnArgs(ctx, "Invalid snapshot interval request: %+v", err)
			hz_handler.Error(w, service_error.BadRequest, err.Error())
		} else {
			sh.monitor.Logger().ErrorArgs(ctx, "An unexpected error occurred while getting snapshot interval: %+v", err)
			hz_handler.Error(w, service_error.Internal, "An unexpected error occurred while getting snapshot interval.")
		}
		return
	}

	response := api.GetSnapshotIntervalResponse{
		Snapshots:          snapshot.HiscoreSnapshot{}.ManyToAPI(result.Snapshots),
		TotalSnapshots:     result.TotalSnapshots,
		SnapshotsWithGains: result.SnapshotsWithGains,
	}

	hz_handler.Ok(w, response)
}

func (sh *SnapshotHandler) GetAllSnapshotsForUser(w http.ResponseWriter, r *http.Request) {
	ctx, span := sh.monitor.StartSpan(r.Context(), "SnapshotHandler.GetAllSnapshotsForUser")
	defer span.End()

	userId := chi.URLParam(r, "userId")
	sh.monitor.Logger().InfoArgs(ctx, "Getting all snapshots for user: %s", userId)

	snapshots, err := sh.service.GetAllSnapshotsForUser(ctx, userId)
	if err != nil {
		sh.monitor.Logger().ErrorArgs(ctx, "An unexpected error occurred while getting all snapshots for user %s: %+v", userId, err)
		hz_handler.Error(w, service_error.Internal, "An unexpected error occurred while getting all snapshots for user.")
		return
	}

	response := api.GetAllSnapshotsForUser{
		Snapshots: snapshot.HiscoreSnapshot{}.ManyToAPI(snapshots),
	}

	hz_handler.Ok(w, response)
}

func (sh *SnapshotHandler) CreateSnapshot(w http.ResponseWriter, r *http.Request) {
	ctx, span := sh.monitor.StartSpan(r.Context(), "SnapshotHandler.CreateSnapshot")
	defer span.End()

	var createSnapshotRequest api.CreateSnapshotRequest
	if ok := hz_handler.ReadBody(w, r, &createSnapshotRequest); !ok {
		sh.monitor.Logger().Warn(ctx, "Failed to read request body for create snapshot")
		return
	}

	sh.monitor.Logger().InfoArgs(ctx, "Creating snapshot for user: %s", createSnapshotRequest.Snapshot.UserId)

	// Convert API type to domain type
	domainSnapshot := snapshot.HiscoreSnapshot{}.FromAPI(createSnapshotRequest.Snapshot)

	result, err := sh.orchestrator.CreateSnapshotWithDelta(ctx, domainSnapshot)
	if err != nil {
		if errors.Is(err, snapshot.ErrSnapshotValidation) || errors.Is(err, hiscore.ErrSnapshotValidation) {
			sh.monitor.Logger().WarnArgs(ctx, "Invalid snapshot request: %+v", err)
			hz_handler.Error(w, service_error.InvalidSnapshot, err.Error())
			return
		}

		sh.monitor.Logger().ErrorArgs(ctx, "An unexpected error occurred while creating snapshot: %+v", err)
		hz_handler.Error(w, service_error.Internal, "An unexpected error occurred while creating snapshot.")
		return
	}

	response := api.CreateSnapshotResponse{
		Snapshot: result.Snapshot.ToAPI(),
	}

	hz_handler.Ok(w, response)
}

func (sh *SnapshotHandler) GetSnapshotForUserNearestTimestamp(w http.ResponseWriter, r *http.Request) {
	ctx, span := sh.monitor.StartSpan(r.Context(), "SnapshotHandler.GetSnapshotForUserNearestTimestamp")
	defer span.End()

	userId := chi.URLParam(r, "userId")

	timestampString := chi.URLParam(r, "timestamp")
	millis, err := strconv.ParseInt(timestampString, 10, 64)
	if err != nil {
		sh.monitor.Logger().WarnArgs(ctx, "Invalid timestamp format for user %s: %s", userId, timestampString)
		hz_handler.Error(w, service_error.BadRequest, "Could not convert timestamp to a number.")
		return
	}

	sh.monitor.Logger().InfoArgs(ctx, "Getting snapshots for user: %s closest to %d", userId, millis)

	snap, err := sh.service.GetSnapshotForUserNearestTimestamp(ctx, userId, millis)
	if err != nil {
		if errors.Is(err, snapshot.ErrSnapshotNotFound) {
			sh.monitor.Logger().WarnArgs(ctx, "Snapshot not found for user %s nearest timestamp %d", userId, millis)
			hz_handler.Error(w, service_error.SnapshotNotFound, "Snapshot not found.")
			return
		}
		sh.monitor.Logger().ErrorArgs(ctx, "An unexpected error occurred while getting snapshot for user %s nearest timestamp: %+v", userId, err)
		hz_handler.Error(w, service_error.Internal, "An unexpected service_error occurred while getting snapshots for user nearest timestamp.")
		return
	}

	response := api.GetSnapshotNearestTimestampResponse{
		Snapshot: snap.ToAPI(),
	}

	hz_handler.Ok(w, response)
}

func (sh *SnapshotHandler) GetSnapshotWithDeltas(w http.ResponseWriter, r *http.Request) {
	ctx, span := sh.monitor.StartSpan(r.Context(), "SnapshotHandler.GetSnapshotWithDeltas")
	defer span.End()

	var request api.GetSnapshotWithDeltasRequest
	if ok := hz_handler.ReadBody(w, r, &request); !ok {
		return
	}

	sh.monitor.Logger().InfoArgs(ctx, "Getting snapshot with deltas for user: %s from %v to %v", request.UserId, request.StartTime, request.EndTime)

	result, err := sh.orchestrator.GetDeltaSummary(ctx, request.UserId, request.StartTime, request.EndTime)
	if err != nil {
		if errors.Is(err, hiscore.ErrSnapshotNotFound) {
			sh.monitor.Logger().WarnArgs(ctx, "Snapshot not found for delta summary request: %+v", err)
			hz_handler.Error(w, service_error.SnapshotNotFound, "No snapshot found near the start time.")
			return
		}
		sh.monitor.Logger().ErrorArgs(ctx, "An unexpected error occurred while getting snapshot with deltas: %+v", err)
		hz_handler.Error(w, service_error.Internal, "An unexpected error occurred while getting snapshot with deltas.")
		return
	}

	// Content negotiation: check Accept header for binary format
	accept := r.Header.Get("Accept")
	if accept == hiscore.BinaryContentType {
		data, err := hiscore.EncodeDeltaSummaryBinary(result)
		if err != nil {
			sh.monitor.Logger().ErrorArgs(ctx, "Failed to encode binary response: %+v", err)
			hz_handler.Error(w, service_error.Internal, "Failed to encode response.")
			return
		}
		w.Header().Set("Content-Type", hiscore.BinaryContentType)
		w.WriteHeader(http.StatusOK)
		w.Write(data)
		return
	}

	// Default: JSON response
	response := api.GetSnapshotWithDeltasResponse{
		Snapshot: result.Snapshot.ToAPI(),
		Deltas:   delta.HiscoreDelta{}.ManyToAPI(result.Deltas),
	}

	hz_handler.Ok(w, response)
}

func (sh *SnapshotHandler) DeleteSnapshot(w http.ResponseWriter, r *http.Request) {
	ctx, span := sh.monitor.StartSpan(r.Context(), "SnapshotHandler.DeleteSnapshot")
	defer span.End()

	id := chi.URLParam(r, "id")
	sh.monitor.Logger().InfoArgs(ctx, "Deleting snapshot: %s", id)

	snap, err := sh.service.DeleteSnapshot(ctx, id)
	if err != nil {
		if errors.Is(err, snapshot.ErrSnapshotNotFound) {
			sh.monitor.Logger().WarnArgs(ctx, "Snapshot not found: %s", id)
			hz_handler.Error(w, service_error.SnapshotNotFound, "Snapshot not found.")
			return
		}
		sh.monitor.Logger().ErrorArgs(ctx, "An unexpected error occurred while deleting snapshot %s: %+v", id, err)
		hz_handler.Error(w, service_error.Internal, "An unexpected error occurred while deleting snapshot.")
		return
	}

	hz_handler.Ok(w, api.DeleteSnapshotResponse{Snapshot: snap.ToAPI()})
}

func (sh *SnapshotHandler) UpdateSkill(w http.ResponseWriter, r *http.Request) {
	ctx, span := sh.monitor.StartSpan(r.Context(), "SnapshotHandler.UpdateSkill")
	defer span.End()

	snapshotId := chi.URLParam(r, "snapshotId")
	activityType := api.ActivityType(chi.URLParam(r, "activityType"))

	if !slices.Contains(api.AllSkillActivityTypes, activityType) {
		sh.monitor.Logger().WarnArgs(ctx, "Unknown skill activity type: %s", activityType)
		hz_handler.Error(w, service_error.InvalidSnapshot, fmt.Sprintf("%q is not a valid skill activity type.", activityType))
		return
	}

	var request api.UpdateSnapshotSkillRequest
	if ok := hz_handler.ReadBody(w, r, &request); !ok {
		return
	}

	domainActivityType := snapshot.ActivityType("").FromAPI(activityType)

	snap, err := sh.service.UpdateSkill(ctx, snapshotId, domainActivityType, request.Level, request.Experience, request.Rank)
	if err != nil {
		if errors.Is(err, snapshot.ErrSnapshotNotFound) {
			sh.monitor.Logger().WarnArgs(ctx, "Snapshot not found: %s", snapshotId)
			hz_handler.Error(w, service_error.SnapshotNotFound, "Snapshot not found.")
			return
		}
		if errors.Is(err, snapshot.ErrSnapshotValidation) {
			sh.monitor.Logger().WarnArgs(ctx, "Invalid snapshot skill update (%s): %v", snapshotId, err)
			hz_handler.Error(w, service_error.InvalidSnapshot, err.Error())
			return
		}
		sh.monitor.Logger().ErrorArgs(ctx, "An unexpected error occurred while updating snapshot skill %s: %+v", snapshotId, err)
		hz_handler.Error(w, service_error.Internal, "An unexpected error occurred while updating snapshot skill.")
		return
	}

	hz_handler.Ok(w, api.UpdateSnapshotSkillResponse{Snapshot: snap.ToAPI()})
}
