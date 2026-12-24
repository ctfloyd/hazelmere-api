package client

import (
	"fmt"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_client"
)

type GroupProgress struct {
	prefix string
	client *hz_client.HttpClient
	config HazelmereConfig
}

func newGroupProgress(client *hz_client.HttpClient, config HazelmereConfig) *GroupProgress {
	return &GroupProgress{
		prefix: "group",
		client: client,
		config: config,
	}
}

func (gp *GroupProgress) GetProgress(groupId string, days int) (api.GetGroupProgressResponse, error) {
	url := fmt.Sprintf("%s/%s/progress?days=%d", gp.getBaseUrl(), groupId, days)
	var response api.GetGroupProgressResponse
	err := gp.client.GetWithHeaders(url, makeHeadersFromConfig(gp.config), &response)
	if err != nil {
		return api.GetGroupProgressResponse{}, err
	}
	return response, nil
}

func (gp *GroupProgress) GetProgressForWindow(groupId string, hours int) (api.GetGroupProgressResponse, error) {
	url := fmt.Sprintf("%s/%s/progress?hours=%d", gp.getBaseUrl(), groupId, hours)
	var response api.GetGroupProgressResponse
	err := gp.client.GetWithHeaders(url, makeHeadersFromConfig(gp.config), &response)
	if err != nil {
		return api.GetGroupProgressResponse{}, err
	}
	return response, nil
}

func (gp *GroupProgress) getBaseUrl() string {
	return fmt.Sprintf("%s/%s", gp.client.GetV1Url(), gp.prefix)
}
