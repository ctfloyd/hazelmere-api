package client

import (
	"errors"
	"fmt"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_client"
)

var ErrSnapshotNotFound = errors.Join(ErrHazelmereClient, errors.New("snapshot not found"))
var ErrInvalidSnapshot = errors.Join(ErrHazelmereClient, errors.New("invalid snapshot"))

type Snapshot struct {
	prefix string
	client *hz_client.HttpClient
	config HazelmereConfig
}

func newSnapshot(client *hz_client.HttpClient, config HazelmereConfig) *Snapshot {
	mappings := map[string]error{
		api.ErrorCodeSnapshotNotFound: ErrSnapshotNotFound,
		api.ErrorCodeInvalidSnapshot:  ErrInvalidSnapshot,
	}
	client.AddErrorMappings(mappings)

	return &Snapshot{
		prefix: "snapshot",
		client: client,
		config: config,
	}
}

func (ss *Snapshot) GetAllSnapshotsForUser(userId string) (api.GetAllSnapshotsForUser, error) {
	url := fmt.Sprintf("%s/%s", ss.getBaseUrl(), userId)
	var response api.GetAllSnapshotsForUser
	err := ss.client.GetWithHeaders(url, makeHeadersFromConfig(ss.config), &response)
	if err != nil {
		return api.GetAllSnapshotsForUser{}, err
	}
	return response, nil
}

func (ss *Snapshot) GetSnapshotForUserNearestTimestamp(userId string, epochMillis int64) (api.GetSnapshotNearestTimestampResponse, error) {
	url := fmt.Sprintf("%s/%s/nearest/%d", ss.getBaseUrl(), userId, epochMillis)
	var response api.GetSnapshotNearestTimestampResponse
	err := ss.client.GetWithHeaders(url, makeHeadersFromConfig(ss.config), &response)
	if err != nil {
		return api.GetSnapshotNearestTimestampResponse{}, err
	}
	return response, nil
}

func (ss *Snapshot) CreateSnapshot(request api.CreateSnapshotRequest) (api.CreateSnapshotResponse, error) {
	url := ss.getBaseUrl()
	var response api.CreateSnapshotResponse
	err := ss.client.PostWithHeaders(url, makeHeadersFromConfig(ss.config), request, &response)
	if err != nil {
		return api.CreateSnapshotResponse{}, err
	}
	return response, nil
}

func (ss *Snapshot) DeleteSnapshot(id string) (api.DeleteSnapshotResponse, error) {
	url := fmt.Sprintf("%s/%s", ss.getBaseUrl(), id)
	var response api.DeleteSnapshotResponse
	err := deleteWithHeaders(url, makeHeadersFromConfig(ss.config), map[string]error{
		api.ErrorCodeSnapshotNotFound: ErrSnapshotNotFound,
	}, &response)
	if err != nil {
		return api.DeleteSnapshotResponse{}, err
	}
	return response, nil
}

func (ss *Snapshot) UpdateSkill(snapshotId string, activityType api.ActivityType, request api.UpdateSnapshotSkillRequest) (api.UpdateSnapshotSkillResponse, error) {
	url := fmt.Sprintf("%s/%s/skill/%s", ss.getBaseUrl(), snapshotId, activityType)
	var response api.UpdateSnapshotSkillResponse
	err := ss.client.PatchWithHeaders(url, makeHeadersFromConfig(ss.config), request, &response)
	if err != nil {
		return api.UpdateSnapshotSkillResponse{}, err
	}
	return response, nil
}

func (ss *Snapshot) getBaseUrl() string {
	return fmt.Sprintf("%s/%s", ss.client.GetV1Url(), ss.prefix)
}
