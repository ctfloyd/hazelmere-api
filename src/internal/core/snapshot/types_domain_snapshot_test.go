package snapshot

import (
	"testing"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

func TestSourceRoundTripsThroughApiAndData(t *testing.T) {
	apiSnapshot := api.HiscoreSnapshot{
		Id:     "snapshot-1",
		UserId: "user-1",
		Source: "wom-backfill",
	}

	domain := HiscoreSnapshot{}.FromAPI(apiSnapshot)
	if domain.Source != apiSnapshot.Source {
		t.Fatalf("expected FromAPI to carry Source, got %q", domain.Source)
	}

	data := domain.ToData()
	if data.Source != apiSnapshot.Source {
		t.Fatalf("expected ToData to carry Source, got %q", data.Source)
	}

	roundTrippedDomain := HiscoreSnapshot{}.FromData(data)
	if roundTrippedDomain.Source != apiSnapshot.Source {
		t.Fatalf("expected FromData to carry Source, got %q", roundTrippedDomain.Source)
	}

	roundTrippedApi := roundTrippedDomain.ToAPI()
	if roundTrippedApi.Source != apiSnapshot.Source {
		t.Fatalf("expected Source to survive API -> domain -> data -> domain -> API, got %q", roundTrippedApi.Source)
	}
}
