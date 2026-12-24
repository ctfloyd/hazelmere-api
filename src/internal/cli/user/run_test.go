package user

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

type recordingUserServer struct {
	user          api.User
	mutatingCalls int
	lastPatchBody api.UpdateUserRequest
	deletedId     string
}

func newRecordingUserServer(user api.User) (*httptest.Server, *recordingUserServer) {
	rec := &recordingUserServer{user: user}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/user/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(api.GetUserByIdResponse{User: rec.user})
			return
		}
		if r.Method == http.MethodDelete {
			rec.mutatingCalls++
			rec.deletedId = r.URL.Path[len("/v1/user/"):]
			_ = json.NewEncoder(w).Encode(api.DeleteUserResponse{User: rec.user})
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/v1/user", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch {
			rec.mutatingCalls++
			_ = json.NewDecoder(r.Body).Decode(&rec.lastPatchBody)
			_ = json.NewEncoder(w).Encode(api.UpdateUserResponse{User: rec.user})
			return
		}
		http.NotFound(w, r)
	})

	return httptest.NewServer(mux), rec
}

func TestRunSetDryRunMakesNoMutatingCall(t *testing.T) {
	server, rec := newRecordingUserServer(api.User{
		Id:               "user-1",
		RunescapeName:    "zezima",
		DiscordChannelId: "old-channel",
		MessageStatus:    api.MessageStatusEnabled,
	})
	defer server.Close()

	err := RunSet("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "user-1", "-discord-channel", "new-channel"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 0 {
		t.Fatalf("expected no mutating calls in dry run, got %d", rec.mutatingCalls)
	}
}

func TestRunSetApplySendsOnlySuppliedFieldChanged(t *testing.T) {
	server, rec := newRecordingUserServer(api.User{
		Id:               "user-1",
		RunescapeName:    "zezima",
		DiscordChannelId: "old-channel",
		MessageStatus:    api.MessageStatusEnabled,
		TrackingStatus:   api.TrackingStatusEnabled,
		AccountType:      api.AccountTypeIronman,
	})
	defer server.Close()

	err := RunSet("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "user-1", "-discord-channel", "new-channel", "-apply"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 1 {
		t.Fatalf("expected exactly one mutating call, got %d", rec.mutatingCalls)
	}
	if rec.lastPatchBody.DiscordChannelId != "new-channel" {
		t.Fatalf("expected the supplied field to be updated, got %+v", rec.lastPatchBody)
	}
	if rec.lastPatchBody.MessageStatus != api.MessageStatusEnabled {
		t.Fatalf("expected the untouched field to be preserved, got %+v", rec.lastPatchBody)
	}
	if rec.lastPatchBody.AccountType != api.AccountTypeIronman {
		t.Fatalf("expected the untouched field to be preserved, got %+v", rec.lastPatchBody)
	}
}

func TestRunSetRejectsUnknownMessageStatus(t *testing.T) {
	server, _ := newRecordingUserServer(api.User{Id: "user-1"})
	defer server.Close()

	err := RunSet("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "user-1", "-message-status", "BOGUS"})
	if err == nil {
		t.Fatal("expected an error for an unknown message status")
	}
}

func TestRunSetRequiresAtLeastOneField(t *testing.T) {
	server, _ := newRecordingUserServer(api.User{Id: "user-1"})
	defer server.Close()

	err := RunSet("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "user-1"})
	if err == nil {
		t.Fatal("expected an error when no fields are supplied")
	}
}

func TestRunDeleteDryRunMakesNoMutatingCall(t *testing.T) {
	server, rec := newRecordingUserServer(api.User{Id: "user-1", RunescapeName: "zezima"})
	defer server.Close()

	err := RunDelete("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "user-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 0 {
		t.Fatalf("expected no mutating calls in dry run, got %d", rec.mutatingCalls)
	}
}

func TestRunDeleteApplyDeletesExactlyOnce(t *testing.T) {
	server, rec := newRecordingUserServer(api.User{Id: "user-1", RunescapeName: "zezima"})
	defer server.Close()

	err := RunDelete("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "user-1", "-apply"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 1 {
		t.Fatalf("expected exactly one mutating call, got %d", rec.mutatingCalls)
	}
	if rec.deletedId != "user-1" {
		t.Fatalf("expected user-1 to be deleted, got %q", rec.deletedId)
	}
}
