package client

import (
	"errors"
	"fmt"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_client"
)

var ErrGroupGoalNotFound = errors.Join(ErrHazelmereClient, errors.New("group goal not found"))
var ErrInvalidGroupGoal = errors.Join(ErrHazelmereClient, errors.New("invalid group goal"))

type GroupGoal struct {
	prefix string
	client *hz_client.HttpClient
	config HazelmereConfig
}

func newGroupGoal(client *hz_client.HttpClient, config HazelmereConfig) *GroupGoal {
	mappings := map[string]error{
		api.ErrorCodeGroupGoalNotFound: ErrGroupGoalNotFound,
		api.ErrorCodeInvalidGroupGoal:  ErrInvalidGroupGoal,
	}
	client.AddErrorMappings(mappings)

	return &GroupGoal{
		prefix: "group",
		client: client,
		config: config,
	}
}

func (gg *GroupGoal) GetGoalsForGroup(groupId string) (api.GetGroupGoalsResponse, error) {
	url := fmt.Sprintf("%s/%s/goal", gg.getBaseUrl(), groupId)
	var response api.GetGroupGoalsResponse
	err := gg.client.GetWithHeaders(url, makeHeadersFromConfig(gg.config), &response)
	if err != nil {
		return api.GetGroupGoalsResponse{}, err
	}
	return response, nil
}

func (gg *GroupGoal) CreateGoal(groupId string, request api.CreateGroupGoalRequest) (api.CreateGroupGoalResponse, error) {
	url := fmt.Sprintf("%s/%s/goal", gg.getBaseUrl(), groupId)
	var response api.CreateGroupGoalResponse
	err := gg.client.PostWithHeaders(url, makeHeadersFromConfig(gg.config), request, &response)
	if err != nil {
		return api.CreateGroupGoalResponse{}, err
	}
	return response, nil
}

func (gg *GroupGoal) UpdateTarget(goalId string, request api.UpdateGroupGoalTargetRequest) (api.UpdateGroupGoalResponse, error) {
	url := fmt.Sprintf("%s/goal/%s/target", gg.getBaseUrl(), goalId)
	var response api.UpdateGroupGoalResponse
	err := gg.client.PatchWithHeaders(url, makeHeadersFromConfig(gg.config), request, &response)
	if err != nil {
		return api.UpdateGroupGoalResponse{}, err
	}
	return response, nil
}

func (gg *GroupGoal) Announce(goalId string) (api.AnnounceGroupGoalResponse, error) {
	url := fmt.Sprintf("%s/goal/%s/announce", gg.getBaseUrl(), goalId)
	var response api.AnnounceGroupGoalResponse
	err := gg.client.PostWithHeaders(url, makeHeadersFromConfig(gg.config), struct{}{}, &response)
	if err != nil {
		return api.AnnounceGroupGoalResponse{}, err
	}
	return response, nil
}

func (gg *GroupGoal) Cancel(goalId string) (api.CancelGroupGoalResponse, error) {
	url := fmt.Sprintf("%s/goal/%s/cancel", gg.getBaseUrl(), goalId)
	var response api.CancelGroupGoalResponse
	err := gg.client.PostWithHeaders(url, makeHeadersFromConfig(gg.config), struct{}{}, &response)
	if err != nil {
		return api.CancelGroupGoalResponse{}, err
	}
	return response, nil
}

func (gg *GroupGoal) Reorder(goalId string, request api.ReorderGroupGoalRequest) (api.ReorderGroupGoalResponse, error) {
	url := fmt.Sprintf("%s/goal/%s/sequence", gg.getBaseUrl(), goalId)
	var response api.ReorderGroupGoalResponse
	err := gg.client.PatchWithHeaders(url, makeHeadersFromConfig(gg.config), request, &response)
	if err != nil {
		return api.ReorderGroupGoalResponse{}, err
	}
	return response, nil
}

func (gg *GroupGoal) Retarget(goalId string, request api.RetargetGroupGoalRequest) (api.RetargetGroupGoalResponse, error) {
	url := fmt.Sprintf("%s/goal/%s", gg.getBaseUrl(), goalId)
	var response api.RetargetGroupGoalResponse
	err := gg.client.PatchWithHeaders(url, makeHeadersFromConfig(gg.config), request, &response)
	if err != nil {
		return api.RetargetGroupGoalResponse{}, err
	}
	return response, nil
}

func (gg *GroupGoal) getBaseUrl() string {
	return fmt.Sprintf("%s/%s", gg.client.GetV1Url(), gg.prefix)
}
