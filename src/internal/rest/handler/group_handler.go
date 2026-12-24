package handler

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/middleware"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-api/src/internal/rest/service_error"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_handler"
	"github.com/go-chi/chi/v5"
	chiWare "github.com/go-chi/chi/v5/middleware"
)

type GroupHandler struct {
	monitor *monitor.Monitor
	service group.GroupService
}

func NewGroupHandler(mon *monitor.Monitor, service group.GroupService) *GroupHandler {
	return &GroupHandler{mon, service}
}

func (gh *GroupHandler) RegisterRoutes(mux *chi.Mux, version ApiVersion, authorizer *middleware.Authorizer) {
	if version == ApiVersionV1 {
		mux.Group(func(r chi.Router) {
			r.Use(chiWare.Timeout(5000 * time.Millisecond))
			r.Get(fmt.Sprintf("/v1/group/{id:%s}", hz_handler.RegexUuid), gh.GetGroupById)
			r.Get("/v1/group", gh.GetAllGroups)
			r.Group(func(secure chi.Router) {
				secure.Use(authorizer.Authorize)
				secure.Post("/v1/group", gh.CreateGroup)
				secure.Patch("/v1/group", gh.UpdateGroup)
				secure.Delete(fmt.Sprintf("/v1/group/{id:%s}", hz_handler.RegexUuid), gh.DeleteGroup)
			})
		})
	}
}

func (gh *GroupHandler) GetGroupById(w http.ResponseWriter, r *http.Request) {
	ctx, span := gh.monitor.StartSpan(r.Context(), "GroupHandler.GetGroupById")
	defer span.End()

	id := chi.URLParam(r, "id")
	gh.monitor.Logger().InfoArgs(ctx, "Getting group by id: %s", id)

	g, err := gh.service.GetGroupById(ctx, id)
	if err != nil {
		gh.writeError(w, r, err, "group "+id)
		return
	}

	hz_handler.Ok(w, api.GetGroupByIdResponse{Group: g.ToAPI()})
}

func (gh *GroupHandler) GetAllGroups(w http.ResponseWriter, r *http.Request) {
	ctx, span := gh.monitor.StartSpan(r.Context(), "GroupHandler.GetAllGroups")
	defer span.End()

	gh.monitor.Logger().Info(ctx, "Getting all groups")

	groups, err := gh.service.GetAllGroups(ctx)
	if err != nil {
		gh.writeError(w, r, err, "all groups")
		return
	}

	hz_handler.Ok(w, api.GetAllGroupsResponse{Groups: group.Group{}.ManyToAPI(groups)})
}

func (gh *GroupHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	ctx, span := gh.monitor.StartSpan(r.Context(), "GroupHandler.CreateGroup")
	defer span.End()

	var request api.CreateGroupRequest
	if ok := hz_handler.ReadBody(w, r, &request); !ok {
		gh.monitor.Logger().Warn(ctx, "Failed to read request body for create group")
		hz_handler.Error(w, service_error.BadRequest, "Request body could not be read.")
		return
	}

	gh.monitor.Logger().InfoArgs(ctx, "Creating group: %s (size %d)", request.Name, request.Size)

	g, err := gh.service.CreateGroup(ctx, group.Group{}.FromCreateRequest(request))
	if err != nil {
		gh.writeError(w, r, err, "group "+request.Name)
		return
	}

	hz_handler.Ok(w, api.CreateGroupResponse{Group: g.ToAPI()})
}

func (gh *GroupHandler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	ctx, span := gh.monitor.StartSpan(r.Context(), "GroupHandler.UpdateGroup")
	defer span.End()

	var request api.UpdateGroupRequest
	if ok := hz_handler.ReadBody(w, r, &request); !ok {
		gh.monitor.Logger().Warn(ctx, "Failed to read request body for update group")
		hz_handler.Error(w, service_error.BadRequest, "Request body could not be read.")
		return
	}

	gh.monitor.Logger().InfoArgs(ctx, "Updating group: %s", request.Id)

	g, err := gh.service.UpdateGroup(ctx, group.Group{}.FromUpdateRequest(request))
	if err != nil {
		gh.writeError(w, r, err, "group "+request.Id)
		return
	}

	hz_handler.Ok(w, api.UpdateGroupResponse{Group: g.ToAPI()})
}

func (gh *GroupHandler) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	ctx, span := gh.monitor.StartSpan(r.Context(), "GroupHandler.DeleteGroup")
	defer span.End()

	id := chi.URLParam(r, "id")
	gh.monitor.Logger().InfoArgs(ctx, "Deleting group: %s", id)

	g, err := gh.service.DeleteGroup(ctx, id)
	if err != nil {
		gh.writeError(w, r, err, "group "+id)
		return
	}

	hz_handler.Ok(w, api.DeleteGroupResponse{Group: g.ToAPI()})
}

func (gh *GroupHandler) writeError(w http.ResponseWriter, r *http.Request, err error, subject string) {
	ctx := r.Context()

	switch {
	case errors.Is(err, group.ErrGroupNotFound):
		gh.monitor.Logger().WarnArgs(ctx, "Group not found: %s", subject)
		hz_handler.Error(w, service_error.GroupNotFound, "Group not found.")
	case errors.Is(err, group.ErrGroupTracked):
		gh.monitor.Logger().WarnArgs(ctx, "Group already tracked: %s", subject)
		hz_handler.Error(w, service_error.GroupAlreadyTracked, "A group with that name and size is already tracked.")
	case errors.Is(err, group.ErrGroupValidation):
		gh.monitor.Logger().WarnArgs(ctx, "Invalid group (%s): %v", subject, err)
		hz_handler.Error(w, service_error.InvalidGroup, "Group is invalid.")
	default:
		gh.monitor.Logger().ErrorArgs(ctx, "An unexpected error occurred while performing the group operation on %s: %+v", subject, err)
		hz_handler.Error(w, service_error.Internal, "An unexpected error occurred while performing the group operation.")
	}
}
