package handler

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_progress"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_snapshot"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/middleware"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-api/src/internal/rest/service_error"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_handler"
	"github.com/go-chi/chi/v5"
	chiWare "github.com/go-chi/chi/v5/middleware"
)

const defaultRankHistoryDays = 30

const maxRankHistoryDays = 365

type GroupSnapshotHandler struct {
	monitor      *monitor.Monitor
	service      group_snapshot.GroupSnapshotService
	orchestrator group_progress.GroupProgressOrchestrator
}

func NewGroupSnapshotHandler(
	mon *monitor.Monitor,
	service group_snapshot.GroupSnapshotService,
	orchestrator group_progress.GroupProgressOrchestrator,
) *GroupSnapshotHandler {
	return &GroupSnapshotHandler{mon, service, orchestrator}
}

func (h *GroupSnapshotHandler) RegisterRoutes(mux *chi.Mux, version ApiVersion, authorizer *middleware.Authorizer) {
	if version == ApiVersionV1 {
		mux.Group(func(r chi.Router) {
			r.Use(chiWare.Timeout(5000 * time.Millisecond))
			r.Get(fmt.Sprintf("/v1/group/{groupId:%s}/snapshot/latest", hz_handler.RegexUuid), h.GetLatestSnapshot)
			r.Get(fmt.Sprintf("/v1/group/{groupId:%s}/snapshot/rank-history", hz_handler.RegexUuid), h.GetRankHistory)
			r.Group(func(secure chi.Router) {
				secure.Use(authorizer.Authorize)
				secure.Post(fmt.Sprintf("/v1/group/{groupId:%s}/snapshot", hz_handler.RegexUuid), h.CreateSnapshot)
				secure.Delete(fmt.Sprintf("/v1/group/{groupId:%s}/snapshot/{snapshotId:%s}", hz_handler.RegexUuid, hz_handler.RegexUuid), h.DeleteSnapshot)
				secure.Patch(fmt.Sprintf("/v1/group/{groupId:%s}/snapshot/{snapshotId:%s}/skill/{activityType}", hz_handler.RegexUuid, hz_handler.RegexUuid), h.UpdateSkill)
			})
		})
	}
}

func (h *GroupSnapshotHandler) GetLatestSnapshot(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.monitor.StartSpan(r.Context(), "GroupSnapshotHandler.GetLatestSnapshot")
	defer span.End()

	groupId := chi.URLParam(r, "groupId")

	snapshot, err := h.service.GetLatestSnapshotForGroup(ctx, groupId)
	if err != nil {
		h.writeError(w, r, err, groupId)
		return
	}

	hz_handler.Ok(w, api.GetLatestGroupSnapshotResponse{Snapshot: snapshot.ToAPI()})
}

func (h *GroupSnapshotHandler) GetRankHistory(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.monitor.StartSpan(r.Context(), "GroupSnapshotHandler.GetRankHistory")
	defer span.End()

	groupId := chi.URLParam(r, "groupId")

	days, err := parseDaysParam(r, defaultRankHistoryDays, maxRankHistoryDays)
	if err != nil {
		h.monitor.Logger().WarnArgs(ctx, "Invalid days parameter for rank history: %v", err)
		hz_handler.Error(w, service_error.BadRequest, err.Error())
		return
	}

	endTime := time.Now()
	startTime := endTime.AddDate(0, 0, -days)

	points, err := h.service.GetRankHistory(ctx, groupId, startTime, endTime)
	if err != nil {
		h.writeError(w, r, err, groupId)
		return
	}

	hz_handler.Ok(w, api.GetGroupRankHistoryResponse{GroupId: groupId, Points: points})
}

func (h *GroupSnapshotHandler) CreateSnapshot(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.monitor.StartSpan(r.Context(), "GroupSnapshotHandler.CreateSnapshot")
	defer span.End()

	groupId := chi.URLParam(r, "groupId")

	var request api.CreateGroupSnapshotRequest
	if ok := hz_handler.ReadBody(w, r, &request); !ok {
		h.monitor.Logger().Warn(ctx, "Failed to read request body for create group snapshot")
		hz_handler.Error(w, service_error.BadRequest, "Request body could not be read.")
		return
	}

	if request.Snapshot.GroupId != "" && request.Snapshot.GroupId != groupId {
		h.monitor.Logger().WarnArgs(ctx, "Group snapshot body group %s does not match path group %s", request.Snapshot.GroupId, groupId)
		hz_handler.Error(w, service_error.BadRequest, "Snapshot groupId does not match the group in the path.")
		return
	}
	request.Snapshot.GroupId = groupId

	snapshot, err := h.orchestrator.RecordSnapshot(ctx, group_snapshot.GroupHiscoreSnapshot{}.FromAPI(request.Snapshot))
	if err != nil {
		h.writeError(w, r, err, groupId)
		return
	}

	hz_handler.Ok(w, api.CreateGroupSnapshotResponse{Snapshot: snapshot.ToAPI()})
}

func (h *GroupSnapshotHandler) DeleteSnapshot(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.monitor.StartSpan(r.Context(), "GroupSnapshotHandler.DeleteSnapshot")
	defer span.End()

	groupId := chi.URLParam(r, "groupId")
	snapshotId := chi.URLParam(r, "snapshotId")

	snap, err := h.service.DeleteSnapshot(ctx, snapshotId)
	if err != nil {
		h.writeError(w, r, err, groupId)
		return
	}

	hz_handler.Ok(w, api.DeleteGroupSnapshotResponse{Snapshot: snap.ToAPI()})
}

func (h *GroupSnapshotHandler) UpdateSkill(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.monitor.StartSpan(r.Context(), "GroupSnapshotHandler.UpdateSkill")
	defer span.End()

	groupId := chi.URLParam(r, "groupId")
	snapshotId := chi.URLParam(r, "snapshotId")
	activityType := api.ActivityType(chi.URLParam(r, "activityType"))

	if !slices.Contains(api.AllSkillActivityTypes, activityType) {
		h.monitor.Logger().WarnArgs(ctx, "Unknown skill activity type: %s", activityType)
		hz_handler.Error(w, service_error.InvalidSnapshot, fmt.Sprintf("%q is not a valid skill activity type.", activityType))
		return
	}

	var request api.UpdateGroupSnapshotSkillRequest
	if ok := hz_handler.ReadBody(w, r, &request); !ok {
		h.monitor.Logger().Warn(ctx, "Failed to read request body for update group snapshot skill")
		hz_handler.Error(w, service_error.BadRequest, "Request body could not be read.")
		return
	}

	snap, err := h.service.UpdateSkill(ctx, snapshotId, string(activityType), request.Level, request.Experience)
	if err != nil {
		h.writeError(w, r, err, groupId)
		return
	}

	hz_handler.Ok(w, api.UpdateGroupSnapshotSkillResponse{Snapshot: snap.ToAPI()})
}

func (h *GroupSnapshotHandler) writeError(w http.ResponseWriter, r *http.Request, err error, groupId string) {
	ctx := r.Context()

	switch {
	case errors.Is(err, group_snapshot.ErrGroupSnapshotNotFound):
		h.monitor.Logger().WarnArgs(ctx, "No group snapshot found for group: %s", groupId)
		hz_handler.Error(w, service_error.SnapshotNotFound, "Group snapshot not found.")
	case errors.Is(err, group_snapshot.ErrGroupNotFound):
		h.monitor.Logger().WarnArgs(ctx, "Group not found: %s", groupId)
		hz_handler.Error(w, service_error.GroupNotFound, "Group not found.")
	case errors.Is(err, group_snapshot.ErrGroupSnapshotValidation):
		h.monitor.Logger().WarnArgs(ctx, "Invalid group snapshot for group %s: %v", groupId, err)
		hz_handler.Error(w, service_error.InvalidSnapshot, "Group snapshot is invalid.")
	default:
		h.monitor.Logger().ErrorArgs(ctx, "An unexpected error occurred while performing the group snapshot operation for group %s: %+v", groupId, err)
		hz_handler.Error(w, service_error.Internal, "An unexpected error occurred while performing the group snapshot operation.")
	}
}

func parseDaysParam(r *http.Request, fallback int, max int) (int, error) {
	raw := r.URL.Query().Get("days")
	if raw == "" {
		return fallback, nil
	}

	days, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("days must be an integer")
	}

	if days < 1 || days > max {
		return 0, fmt.Errorf("days must be between 1 and %d", max)
	}

	return days, nil
}

func parseWindowParam(r *http.Request, fallbackDays int, maxDays int) (time.Duration, error) {
	daysRaw := r.URL.Query().Get("days")
	hoursRaw := r.URL.Query().Get("hours")

	if daysRaw != "" && hoursRaw != "" {
		return 0, fmt.Errorf("days and hours are mutually exclusive")
	}

	if hoursRaw != "" {
		hours, err := strconv.Atoi(hoursRaw)
		if err != nil {
			return 0, fmt.Errorf("hours must be an integer")
		}

		maxHours := maxDays * 24
		if hours < 1 || hours > maxHours {
			return 0, fmt.Errorf("hours must be between 1 and %d", maxHours)
		}

		return time.Duration(hours) * time.Hour, nil
	}

	days, err := parseDaysParam(r, fallbackDays, maxDays)
	if err != nil {
		return 0, err
	}

	return time.Duration(days) * 24 * time.Hour, nil
}
