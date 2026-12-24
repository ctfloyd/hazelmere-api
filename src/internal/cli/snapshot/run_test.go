package snapshot

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

type recordingSnapshotServer struct {
	snapshot      api.HiscoreSnapshot
	mutatingCalls int
	lastPatchBody api.UpdateSnapshotSkillRequest
	lastActivity  string
	deletedId     string
}

func newRecordingSnapshotServer(snap api.HiscoreSnapshot) (*httptest.Server, *recordingSnapshotServer) {
	rec := &recordingSnapshotServer{snapshot: snap}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/snapshot/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			rec.mutatingCalls++
			rec.deletedId = r.URL.Path[len("/v1/snapshot/"):]
			_ = json.NewEncoder(w).Encode(api.DeleteSnapshotResponse{Snapshot: rec.snapshot})
			return
		}
		if r.Method == http.MethodPatch {
			rec.mutatingCalls++
			rest := r.URL.Path[len("/v1/snapshot/"):]
			const sep = "/skill/"
			if idx := indexOf(rest, sep); idx >= 0 {
				rec.lastActivity = rest[idx+len(sep):]
			}
			_ = json.NewDecoder(r.Body).Decode(&rec.lastPatchBody)
			_ = json.NewEncoder(w).Encode(api.UpdateSnapshotSkillResponse{Snapshot: rec.snapshot})
			return
		}
		http.NotFound(w, r)
	})

	return httptest.NewServer(mux), rec
}

func indexOf(haystack string, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}

func TestRunSetSkillDryRunMakesNoMutatingCall(t *testing.T) {
	server, rec := newRecordingSnapshotServer(api.HiscoreSnapshot{Id: "snap-1"})
	defer server.Close()

	err := RunSetSkill("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "snap-1", "-skill", "attack", "-level", "99"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 0 {
		t.Fatalf("expected no mutating calls in dry run, got %d", rec.mutatingCalls)
	}
}

func TestRunSetSkillSendsOnlySuppliedFields(t *testing.T) {
	server, rec := newRecordingSnapshotServer(api.HiscoreSnapshot{Id: "snap-1"})
	defer server.Close()

	err := RunSetSkill("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "snap-1", "-skill", "attack", "-level", "0", "-apply"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 1 {
		t.Fatalf("expected exactly one mutating call, got %d", rec.mutatingCalls)
	}
	if rec.lastActivity != "ATTACK" {
		t.Fatalf("expected activity ATTACK, got %q", rec.lastActivity)
	}
	if rec.lastPatchBody.Level == nil || *rec.lastPatchBody.Level != 0 {
		t.Fatalf("expected an explicitly supplied zero level to be sent, got %+v", rec.lastPatchBody.Level)
	}
	if rec.lastPatchBody.Experience != nil {
		t.Fatalf("expected experience to be omitted when not supplied, got %+v", rec.lastPatchBody.Experience)
	}
}

func TestRunSetSkillRejectsUnknownActivityType(t *testing.T) {
	server, _ := newRecordingSnapshotServer(api.HiscoreSnapshot{Id: "snap-1"})
	defer server.Close()

	err := RunSetSkill("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "snap-1", "-skill", "not-a-skill", "-level", "1"})
	if err == nil {
		t.Fatal("expected an error for an unknown activity type")
	}
}

func TestRunSetSkillRequiresAtLeastOneField(t *testing.T) {
	server, _ := newRecordingSnapshotServer(api.HiscoreSnapshot{Id: "snap-1"})
	defer server.Close()

	err := RunSetSkill("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "snap-1", "-skill", "attack"})
	if err == nil {
		t.Fatal("expected an error when no fields are supplied")
	}
}

func TestRunDeleteDryRunMakesNoMutatingCall(t *testing.T) {
	server, rec := newRecordingSnapshotServer(api.HiscoreSnapshot{Id: "snap-1"})
	defer server.Close()

	err := RunDelete("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "snap-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 0 {
		t.Fatalf("expected no mutating calls in dry run, got %d", rec.mutatingCalls)
	}
}

func TestRunDeleteApplyDeletesExactlyOnce(t *testing.T) {
	server, rec := newRecordingSnapshotServer(api.HiscoreSnapshot{Id: "snap-1"})
	defer server.Close()

	err := RunDelete("dev", "", []string{"-host", server.URL, "-token", "t", "-id", "snap-1", "-apply"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 1 {
		t.Fatalf("expected exactly one mutating call, got %d", rec.mutatingCalls)
	}
	if rec.deletedId != "snap-1" {
		t.Fatalf("expected snap-1 to be deleted, got %q", rec.deletedId)
	}
}
