package goal

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

type recordingGoalServer struct {
	group         api.Group
	goals         []api.GroupGoal
	mutatingCalls int
	lastSequence  int
	lastRetarget  api.RetargetGroupGoalRequest
}

func newRecordingGoalServer(group api.Group, goals []api.GroupGoal) (*httptest.Server, *recordingGoalServer) {
	rec := &recordingGoalServer{group: group, goals: goals}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/group", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(api.GetAllGroupsResponse{Groups: []api.Group{rec.group}})
	})
	mux.HandleFunc("/v1/group/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/group/"+rec.group.Id+"/goal" {
			_ = json.NewEncoder(w).Encode(api.GetGroupGoalsResponse{Goals: rec.goals})
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/v1/group/goal/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && hasSuffix(r.URL.Path, "/cancel"):
			rec.mutatingCalls++
			goal := rec.goals[0]
			goal.Status = api.GroupGoalStatusCancelled
			_ = json.NewEncoder(w).Encode(api.CancelGroupGoalResponse{Goal: goal})
		case r.Method == http.MethodPatch && hasSuffix(r.URL.Path, "/sequence"):
			rec.mutatingCalls++
			var body api.ReorderGroupGoalRequest
			_ = json.NewDecoder(r.Body).Decode(&body)
			rec.lastSequence = body.Sequence
			goal := rec.goals[0]
			goal.Sequence = body.Sequence
			_ = json.NewEncoder(w).Encode(api.ReorderGroupGoalResponse{Goal: goal})
		case r.Method == http.MethodPatch:
			rec.mutatingCalls++
			var body api.RetargetGroupGoalRequest
			_ = json.NewDecoder(r.Body).Decode(&body)
			rec.lastRetarget = body
			goal := rec.goals[0]
			goal.TargetRank = body.TargetRank
			goal.TargetGroupName = body.TargetGroupName
			_ = json.NewEncoder(w).Encode(api.RetargetGroupGoalResponse{Goal: goal})
		default:
			http.NotFound(w, r)
		}
	})

	return httptest.NewServer(mux), rec
}

func hasSuffix(s string, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}

func baseGoals() []api.GroupGoal {
	return []api.GroupGoal{
		{Id: "goal-1", GroupId: "group-1", Type: api.GroupGoalTypePosition, TargetRank: 400, Sequence: 1, Status: api.GroupGoalStatusActive},
		{Id: "goal-2", GroupId: "group-1", Type: api.GroupGoalTypePosition, TargetRank: 300, Sequence: 2, Status: api.GroupGoalStatusPending},
	}
}

func TestRunCancelDryRunMakesNoMutatingCall(t *testing.T) {
	server, rec := newRecordingGoalServer(api.Group{Id: "group-1", Name: "PIMPSHRIMP"}, baseGoals())
	defer server.Close()

	err := RunCancel("dev", "", []string{"-host", server.URL, "-token", "t", "-group", "PIMPSHRIMP", "-position", "1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 0 {
		t.Fatalf("expected no mutating calls in dry run, got %d", rec.mutatingCalls)
	}
}

func TestRunCancelApplyCancelsExactlyOnce(t *testing.T) {
	server, rec := newRecordingGoalServer(api.Group{Id: "group-1", Name: "PIMPSHRIMP"}, baseGoals())
	defer server.Close()

	err := RunCancel("dev", "", []string{"-host", server.URL, "-token", "t", "-group", "PIMPSHRIMP", "-position", "1", "-apply"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 1 {
		t.Fatalf("expected exactly one mutating call, got %d", rec.mutatingCalls)
	}
}

func TestRunCancelRejectsOutOfRangePosition(t *testing.T) {
	server, _ := newRecordingGoalServer(api.Group{Id: "group-1", Name: "PIMPSHRIMP"}, baseGoals())
	defer server.Close()

	err := RunCancel("dev", "", []string{"-host", server.URL, "-token", "t", "-group", "PIMPSHRIMP", "-position", "99"})
	if err == nil {
		t.Fatal("expected an error for an out-of-range position")
	}
}

func TestRunMoveDryRunMakesNoMutatingCall(t *testing.T) {
	server, rec := newRecordingGoalServer(api.Group{Id: "group-1", Name: "PIMPSHRIMP"}, baseGoals())
	defer server.Close()

	err := RunMove("dev", "", []string{"-host", server.URL, "-token", "t", "-group", "PIMPSHRIMP", "-position", "2", "-to", "1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 0 {
		t.Fatalf("expected no mutating calls in dry run, got %d", rec.mutatingCalls)
	}
}

func TestRunMoveApplyMovesExactlyOnce(t *testing.T) {
	server, rec := newRecordingGoalServer(api.Group{Id: "group-1", Name: "PIMPSHRIMP"}, baseGoals())
	defer server.Close()

	err := RunMove("dev", "", []string{"-host", server.URL, "-token", "t", "-group", "PIMPSHRIMP", "-position", "2", "-to", "1", "-apply"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 1 {
		t.Fatalf("expected exactly one mutating call, got %d", rec.mutatingCalls)
	}
	if rec.lastSequence != 1 {
		t.Fatalf("expected sequence 1, got %d", rec.lastSequence)
	}
}

func TestRunRetargetDryRunMakesNoMutatingCall(t *testing.T) {
	server, rec := newRecordingGoalServer(api.Group{Id: "group-1", Name: "PIMPSHRIMP"}, baseGoals())
	defer server.Close()

	err := RunRetarget("dev", "", []string{"-host", server.URL, "-token", "t", "-group", "PIMPSHRIMP", "-position", "2", "-target-rank", "300"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 0 {
		t.Fatalf("expected no mutating calls in dry run, got %d", rec.mutatingCalls)
	}
}

func TestRunRetargetApplyRetargetsExactlyOnce(t *testing.T) {
	server, rec := newRecordingGoalServer(api.Group{Id: "group-1", Name: "PIMPSHRIMP"}, baseGoals())
	defer server.Close()

	err := RunRetarget("dev", "", []string{"-host", server.URL, "-token", "t", "-group", "PIMPSHRIMP", "-position", "2", "-overtake", "RIVALGROUP", "-apply"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.mutatingCalls != 1 {
		t.Fatalf("expected exactly one mutating call, got %d", rec.mutatingCalls)
	}
	if rec.lastRetarget.TargetGroupName != "RIVALGROUP" {
		t.Fatalf("expected the overtake target to be sent, got %+v", rec.lastRetarget)
	}
}

func TestRunRetargetRequiresExactlyOneTarget(t *testing.T) {
	server, _ := newRecordingGoalServer(api.Group{Id: "group-1", Name: "PIMPSHRIMP"}, baseGoals())
	defer server.Close()

	err := RunRetarget("dev", "", []string{"-host", server.URL, "-token", "t", "-group", "PIMPSHRIMP", "-position", "2", "-target-rank", "300", "-overtake", "RIVALGROUP"})
	if err == nil {
		t.Fatal("expected an error when both -target-rank and -overtake are supplied")
	}
}
