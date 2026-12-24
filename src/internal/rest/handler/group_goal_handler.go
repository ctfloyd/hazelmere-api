package handler

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_goal"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/middleware"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-api/src/internal/rest/service_error"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_handler"
	"github.com/go-chi/chi/v5"
	chiWare "github.com/go-chi/chi/v5/middleware"
)

type GroupGoalHandler struct {
	monitor *monitor.Monitor
	service group_goal.GroupGoalService
}

func NewGroupGoalHandler(mon *monitor.Monitor, service group_goal.GroupGoalService) *GroupGoalHandler {
	return &GroupGoalHandler{mon, service}
}

func (h *GroupGoalHandler) RegisterRoutes(mux *chi.Mux, version ApiVersion, authorizer *middleware.Authorizer) {
	if version == ApiVersionV1 {
		mux.Group(func(r chi.Router) {
			r.Use(chiWare.Timeout(5000 * time.Millisecond))
			r.Get(fmt.Sprintf("/v1/group/{groupId:%s}/goal", hz_handler.RegexUuid), h.GetGoals)
			r.Group(func(secure chi.Router) {
				secure.Use(authorizer.Authorize)
				secure.Post(fmt.Sprintf("/v1/group/{groupId:%s}/goal", hz_handler.RegexUuid), h.CreateGoal)
				secure.Patch(fmt.Sprintf("/v1/group/goal/{goalId:%s}/target", hz_handler.RegexUuid), h.UpdateTarget)
				secure.Post(fmt.Sprintf("/v1/group/goal/{goalId:%s}/announce", hz_handler.RegexUuid), h.Announce)
				secure.Post(fmt.Sprintf("/v1/group/goal/{goalId:%s}/cancel", hz_handler.RegexUuid), h.Cancel)
				secure.Patch(fmt.Sprintf("/v1/group/goal/{goalId:%s}/sequence", hz_handler.RegexUuid), h.Reorder)
				secure.Patch(fmt.Sprintf("/v1/group/goal/{goalId:%s}", hz_handler.RegexUuid), h.Retarget)
			})
		})
	}
}

func (h *GroupGoalHandler) GetGoals(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.monitor.StartSpan(r.Context(), "GroupGoalHandler.GetGoals")
	defer span.End()

	groupId := chi.URLParam(r, "groupId")

	goals, err := h.service.GetGoalsForGroup(ctx, groupId)
	if err != nil {
		h.writeError(w, r, err, groupId)
		return
	}

	hz_handler.Ok(w, api.GetGroupGoalsResponse{Goals: group_goal.GroupGoal{}.ManyToAPI(goals)})
}

func (h *GroupGoalHandler) CreateGoal(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.monitor.StartSpan(r.Context(), "GroupGoalHandler.CreateGoal")
	defer span.End()

	groupId := chi.URLParam(r, "groupId")

	var request api.CreateGroupGoalRequest
	if ok := hz_handler.ReadBody(w, r, &request); !ok {
		h.monitor.Logger().Warn(ctx, "Failed to read request body for create group goal")
		hz_handler.Error(w, service_error.BadRequest, "Request body could not be read.")
		return
	}

	goal, err := h.service.CreateGoal(ctx, group_goal.GroupGoal{}.FromCreateRequest(groupId, request))
	if err != nil {
		h.writeError(w, r, err, groupId)
		return
	}

	hz_handler.Ok(w, api.CreateGroupGoalResponse{Goal: goal.ToAPI()})
}

func (h *GroupGoalHandler) UpdateTarget(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.monitor.StartSpan(r.Context(), "GroupGoalHandler.UpdateTarget")
	defer span.End()

	goalId := chi.URLParam(r, "goalId")

	var request api.UpdateGroupGoalTargetRequest
	if ok := hz_handler.ReadBody(w, r, &request); !ok {
		h.monitor.Logger().Warn(ctx, "Failed to read request body for update target")
		hz_handler.Error(w, service_error.BadRequest, "Request body could not be read.")
		return
	}

	goal, err := h.service.UpdateTarget(ctx, goalId, group_goal.TargetObservation{
		GroupRank:        request.TargetGroupRank,
		HolderName:       request.TargetHolderName,
		HolderTotalLevel: request.TargetHolderTotalLevel,
	})
	if err != nil {
		h.writeError(w, r, err, goalId)
		return
	}

	hz_handler.Ok(w, api.UpdateGroupGoalResponse{Goal: goal.ToAPI()})
}

func (h *GroupGoalHandler) Announce(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.monitor.StartSpan(r.Context(), "GroupGoalHandler.Announce")
	defer span.End()

	goalId := chi.URLParam(r, "goalId")

	goal, err := h.service.MarkAnnounced(ctx, goalId)
	if err != nil {
		h.writeError(w, r, err, goalId)
		return
	}

	hz_handler.Ok(w, api.AnnounceGroupGoalResponse{Goal: goal.ToAPI()})
}

func (h *GroupGoalHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.monitor.StartSpan(r.Context(), "GroupGoalHandler.Cancel")
	defer span.End()

	goalId := chi.URLParam(r, "goalId")

	goal, err := h.service.Cancel(ctx, goalId)
	if err != nil {
		h.writeError(w, r, err, goalId)
		return
	}

	hz_handler.Ok(w, api.CancelGroupGoalResponse{Goal: goal.ToAPI()})
}

func (h *GroupGoalHandler) Reorder(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.monitor.StartSpan(r.Context(), "GroupGoalHandler.Reorder")
	defer span.End()

	goalId := chi.URLParam(r, "goalId")

	var request api.ReorderGroupGoalRequest
	if ok := hz_handler.ReadBody(w, r, &request); !ok {
		h.monitor.Logger().Warn(ctx, "Failed to read request body for reorder group goal")
		hz_handler.Error(w, service_error.BadRequest, "Request body could not be read.")
		return
	}

	goal, err := h.service.Reorder(ctx, goalId, request.Sequence)
	if err != nil {
		h.writeError(w, r, err, goalId)
		return
	}

	hz_handler.Ok(w, api.ReorderGroupGoalResponse{Goal: goal.ToAPI()})
}

func (h *GroupGoalHandler) Retarget(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.monitor.StartSpan(r.Context(), "GroupGoalHandler.Retarget")
	defer span.End()

	goalId := chi.URLParam(r, "goalId")

	var request api.RetargetGroupGoalRequest
	if ok := hz_handler.ReadBody(w, r, &request); !ok {
		h.monitor.Logger().Warn(ctx, "Failed to read request body for retarget group goal")
		hz_handler.Error(w, service_error.BadRequest, "Request body could not be read.")
		return
	}

	goal, err := h.service.Retarget(ctx, goalId, request.TargetRank, request.TargetGroupName)
	if err != nil {
		h.writeError(w, r, err, goalId)
		return
	}

	hz_handler.Ok(w, api.RetargetGroupGoalResponse{Goal: goal.ToAPI()})
}

func (h *GroupGoalHandler) writeError(w http.ResponseWriter, r *http.Request, err error, subject string) {
	ctx := r.Context()

	switch {
	case errors.Is(err, group_goal.ErrGoalNotFound):
		h.monitor.Logger().WarnArgs(ctx, "Group goal not found: %s", subject)
		hz_handler.Error(w, service_error.GroupGoalNotFound, "Group goal not found.")
	case errors.Is(err, group_goal.ErrGroupNotFound):
		h.monitor.Logger().WarnArgs(ctx, "Group not found: %s", subject)
		hz_handler.Error(w, service_error.GroupNotFound, "Group not found.")
	case errors.Is(err, group_goal.ErrGoalValidation):
		h.monitor.Logger().WarnArgs(ctx, "Invalid group goal (%s): %v", subject, err)
		hz_handler.Error(w, service_error.InvalidGroupGoal, "Group goal is invalid.")
	default:
		h.monitor.Logger().ErrorArgs(ctx, "An unexpected error occurred while performing the group goal operation on %s: %+v", subject, err)
		hz_handler.Error(w, service_error.Internal, "An unexpected error occurred while performing the group goal operation.")
	}
}
