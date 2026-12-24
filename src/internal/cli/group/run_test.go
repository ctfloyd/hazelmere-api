package group

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

type recordingGroupServer struct {
	group         api.Group
	mutatingCalls int
	lastPatchBody api.UpdateGroupRequest
	deletedId     string
}

func newRecordingGroupServer(group api.Group) (*httptest.Server, *recordingGroupServer) {
	rec := &recordingGroupServer{group: group}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/group/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(api.GetGroupByIdResponse{Group: rec.group})
			return
		}
		if r.Method == http.MethodDelete {
			rec.mutatingCalls++
			rec.deletedId = r.URL.Path[len("/v1/group/"):]
			_ = json.NewEncoder(w).Encode(api.DeleteGroupResponse{Group: rec.group})
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/v1/group", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch {
			rec.mutatingCalls++
			_ = json.NewDecoder(r.Body).Decode(&rec.lastPatchBody)
			_ = json.NewEncoder(w).Encode(api.UpdateGroupResponse{Group: rec.group})
			return
		}
		http.NotFound(w, r)
	})

	return httptest.NewServer(mux), rec
}

func TestRunSetDryRunMakesNoMutatingCall(t *testing.T) {
	server, rec := newRecordingGroupServer(api.Group{
		Id:   "group-1",
		Name: "PIMPSHRIMP",
		Size: 4,
	})
	defer server.Close()

	err := RunSet("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "group-1", "-theme", "pimps"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 0 {
		t.Fatalf("expected no mutating calls in dry run, got %d", rec.mutatingCalls)
	}
}

func TestRunSetApplyPreservesUntouchedFields(t *testing.T) {
	server, rec := newRecordingGroupServer(api.Group{
		Id:               "group-1",
		Name:             "PIMPSHRIMP",
		Size:             4,
		GameMode:         api.GroupGameModeHardcoreGroupIronman,
		Theme:            "old-theme",
		DiscordChannelId: "chan-1",
		TrackingStatus:   api.TrackingStatusEnabled,
	})
	defer server.Close()

	err := RunSet("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "group-1", "-theme", "new-theme", "-apply"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 1 {
		t.Fatalf("expected exactly one mutating call, got %d", rec.mutatingCalls)
	}
	if rec.lastPatchBody.Theme != "new-theme" {
		t.Fatalf("expected the supplied field to change, got %+v", rec.lastPatchBody)
	}
	if rec.lastPatchBody.DiscordChannelId != "chan-1" {
		t.Fatalf("expected the untouched field to be preserved, got %+v", rec.lastPatchBody)
	}
	if rec.lastPatchBody.GameMode != api.GroupGameModeHardcoreGroupIronman {
		t.Fatalf("expected the untouched field to be preserved, got %+v", rec.lastPatchBody)
	}
}

func TestRunSetRejectsUnknownTrackingStatus(t *testing.T) {
	server, _ := newRecordingGroupServer(api.Group{Id: "group-1"})
	defer server.Close()

	err := RunSet("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "group-1", "-tracking-status", "BOGUS"})
	if err == nil {
		t.Fatal("expected an error for an unknown tracking status")
	}
}

func TestRunDeleteDryRunMakesNoMutatingCall(t *testing.T) {
	server, rec := newRecordingGroupServer(api.Group{Id: "group-1", Name: "PIMPSHRIMP"})
	defer server.Close()

	err := RunDelete("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "group-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 0 {
		t.Fatalf("expected no mutating calls in dry run, got %d", rec.mutatingCalls)
	}
}

func TestRunDeleteApplyDeletesExactlyOnce(t *testing.T) {
	server, rec := newRecordingGroupServer(api.Group{Id: "group-1", Name: "PIMPSHRIMP"})
	defer server.Close()

	err := RunDelete("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "group-1", "-apply"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 1 {
		t.Fatalf("expected exactly one mutating call, got %d", rec.mutatingCalls)
	}
	if rec.deletedId != "group-1" {
		t.Fatalf("expected group-1 to be deleted, got %q", rec.deletedId)
	}
}
