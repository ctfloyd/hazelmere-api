package client

import (
	"errors"
	"fmt"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_client"
)

var ErrGroupNotFound = errors.Join(ErrHazelmereClient, errors.New("group not found"))
var ErrInvalidGroup = errors.Join(ErrHazelmereClient, errors.New("invalid group"))
var ErrGroupAlreadyTracked = errors.Join(ErrHazelmereClient, errors.New("group already tracked"))

type Group struct {
	prefix string
	client *hz_client.HttpClient
	config HazelmereConfig
}

func newGroup(client *hz_client.HttpClient, config HazelmereConfig) *Group {
	mappings := map[string]error{
		api.ErrorCodeGroupNotFound:       ErrGroupNotFound,
		api.ErrorCodeInvalidGroup:        ErrInvalidGroup,
		api.ErrorCodeGroupAlreadyTracked: ErrGroupAlreadyTracked,
	}
	client.AddErrorMappings(mappings)

	return &Group{
		prefix: "group",
		client: client,
		config: config,
	}
}

func (group *Group) GetAllGroups() (api.GetAllGroupsResponse, error) {
	var response api.GetAllGroupsResponse
	err := group.client.GetWithHeaders(group.getBaseUrl(), makeHeadersFromConfig(group.config), &response)
	if err != nil {
		return api.GetAllGroupsResponse{}, err
	}
	return response, nil
}

func (group *Group) GetGroupById(id string) (api.GetGroupByIdResponse, error) {
	url := fmt.Sprintf("%s/%s", group.getBaseUrl(), id)
	var response api.GetGroupByIdResponse
	err := group.client.GetWithHeaders(url, makeHeadersFromConfig(group.config), &response)
	if err != nil {
		return api.GetGroupByIdResponse{}, err
	}
	return response, nil
}

func (group *Group) CreateGroup(request api.CreateGroupRequest) (api.CreateGroupResponse, error) {
	var response api.CreateGroupResponse
	err := group.client.PostWithHeaders(group.getBaseUrl(), makeHeadersFromConfig(group.config), request, &response)
	if err != nil {
		return api.CreateGroupResponse{}, err
	}
	return response, nil
}

func (group *Group) UpdateGroup(request api.UpdateGroupRequest) (api.UpdateGroupResponse, error) {
	var response api.UpdateGroupResponse
	err := group.client.PatchWithHeaders(group.getBaseUrl(), makeHeadersFromConfig(group.config), request, &response)
	if err != nil {
		return api.UpdateGroupResponse{}, err
	}
	return response, nil
}

func (group *Group) DeleteGroup(id string) (api.DeleteGroupResponse, error) {
	url := fmt.Sprintf("%s/%s", group.getBaseUrl(), id)
	var response api.DeleteGroupResponse
	err := deleteWithHeaders(url, makeHeadersFromConfig(group.config), map[string]error{
		api.ErrorCodeGroupNotFound: ErrGroupNotFound,
	}, &response)
	if err != nil {
		return api.DeleteGroupResponse{}, err
	}
	return response, nil
}

func (group *Group) getBaseUrl() string {
	return fmt.Sprintf("%s/%s", group.client.GetV1Url(), group.prefix)
}
