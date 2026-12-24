package client

import (
	"errors"
	"fmt"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_client"
)

var ErrGroupSnapshotNotFound = errors.Join(ErrHazelmereClient, errors.New("group snapshot not found"))

type GroupSnapshot struct {
	prefix string
	client *hz_client.HttpClient
	config HazelmereConfig
}

func newGroupSnapshot(client *hz_client.HttpClient, config HazelmereConfig) *GroupSnapshot {
	return &GroupSnapshot{
		prefix: "group",
		client: client,
		config: config,
	}
}

func (gs *GroupSnapshot) GetLatestSnapshotForGroup(groupId string) (api.GetLatestGroupSnapshotResponse, error) {
	url := fmt.Sprintf("%s/%s/snapshot/latest", gs.getBaseUrl(), groupId)
	var response api.GetLatestGroupSnapshotResponse
	err := gs.client.GetWithHeaders(url, makeHeadersFromConfig(gs.config), &response)
	if err != nil {
		return api.GetLatestGroupSnapshotResponse{}, err
	}
	return response, nil
}

func (gs *GroupSnapshot) GetRankHistory(groupId string, days int) (api.GetGroupRankHistoryResponse, error) {
	url := fmt.Sprintf("%s/%s/snapshot/rank-history?days=%d", gs.getBaseUrl(), groupId, days)
	var response api.GetGroupRankHistoryResponse
	err := gs.client.GetWithHeaders(url, makeHeadersFromConfig(gs.config), &response)
	if err != nil {
		return api.GetGroupRankHistoryResponse{}, err
	}
	return response, nil
}

func (gs *GroupSnapshot) CreateSnapshot(groupId string, request api.CreateGroupSnapshotRequest) (api.CreateGroupSnapshotResponse, error) {
	url := fmt.Sprintf("%s/%s/snapshot", gs.getBaseUrl(), groupId)
	var response api.CreateGroupSnapshotResponse
	err := gs.client.PostWithHeaders(url, makeHeadersFromConfig(gs.config), request, &response)
	if err != nil {
		return api.CreateGroupSnapshotResponse{}, err
	}
	return response, nil
}

func (gs *GroupSnapshot) DeleteSnapshot(groupId string, snapshotId string) (api.DeleteGroupSnapshotResponse, error) {
	url := fmt.Sprintf("%s/%s/snapshot/%s", gs.getBaseUrl(), groupId, snapshotId)
	var response api.DeleteGroupSnapshotResponse
	err := deleteWithHeaders(url, makeHeadersFromConfig(gs.config), map[string]error{
		api.ErrorCodeSnapshotNotFound: ErrGroupSnapshotNotFound,
	}, &response)
	if err != nil {
		return api.DeleteGroupSnapshotResponse{}, err
	}
	return response, nil
}

func (gs *GroupSnapshot) UpdateSkill(groupId string, snapshotId string, activityType api.ActivityType, request api.UpdateGroupSnapshotSkillRequest) (api.UpdateGroupSnapshotSkillResponse, error) {
	url := fmt.Sprintf("%s/%s/snapshot/%s/skill/%s", gs.getBaseUrl(), groupId, snapshotId, activityType)
	var response api.UpdateGroupSnapshotSkillResponse
	err := gs.client.PatchWithHeaders(url, makeHeadersFromConfig(gs.config), request, &response)
	if err != nil {
		return api.UpdateGroupSnapshotSkillResponse{}, err
	}
	return response, nil
}

func (gs *GroupSnapshot) getBaseUrl() string {
	return fmt.Sprintf("%s/%s", gs.client.GetV1Url(), gs.prefix)
}
