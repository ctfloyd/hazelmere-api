package handler

import (
	"errors"
	"fmt"
	"net/http"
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

const defaultProgressDays = 1

const maxProgressDays = 365

type GroupProgressHandler struct {
	monitor      *monitor.Monitor
	orchestrator group_progress.GroupProgressOrchestrator
}

func NewGroupProgressHandler(mon *monitor.Monitor, orchestrator group_progress.GroupProgressOrchestrator) *GroupProgressHandler {
	return &GroupProgressHandler{mon, orchestrator}
}

func (h *GroupProgressHandler) RegisterRoutes(mux *chi.Mux, version ApiVersion, authorizer *middleware.Authorizer) {
	if version == ApiVersionV1 {
		mux.Group(func(r chi.Router) {
			r.Use(chiWare.Timeout(10 * time.Second))
			r.Get(fmt.Sprintf("/v1/group/{groupId:%s}/progress", hz_handler.RegexUuid), h.GetProgress)
		})
	}
}

func (h *GroupProgressHandler) GetProgress(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.monitor.StartSpan(r.Context(), "GroupProgressHandler.GetProgress")
	defer span.End()

	groupId := chi.URLParam(r, "groupId")

	days, err := parseDaysParam(r, defaultProgressDays, maxProgressDays)
	if err != nil {
		h.monitor.Logger().WarnArgs(ctx, "Invalid days parameter for group progress: %v", err)
		hz_handler.Error(w, service_error.BadRequest, err.Error())
		return
	}

	progress, err := h.orchestrator.GetProgress(ctx, groupId, time.Duration(days)*24*time.Hour)
	if err != nil {
		switch {
		case errors.Is(err, group_progress.ErrGroupNotFound):
			h.monitor.Logger().WarnArgs(ctx, "Group not found: %s", groupId)
			hz_handler.Error(w, service_error.GroupNotFound, "Group not found.")
		case errors.Is(err, group_snapshot.ErrGroupSnapshotNotFound):
			h.monitor.Logger().WarnArgs(ctx, "No group snapshot recorded yet for group: %s", groupId)
			hz_handler.Error(w, service_error.SnapshotNotFound, "Group has not been snapshotted yet.")
		default:
			h.monitor.Logger().ErrorArgs(ctx, "An unexpected error occurred while building progress for group %s: %+v", groupId, err)
			hz_handler.Error(w, service_error.Internal, "An unexpected error occurred while performing the group progress operation.")
		}
		return
	}

	hz_handler.Ok(w, api.GetGroupProgressResponse{Progress: progress})
}
