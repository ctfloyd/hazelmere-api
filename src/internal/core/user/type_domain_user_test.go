package user

import (
	"testing"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

func TestFromUpdateRequestPreservesOmittedTrackingStatusAndAccountType(t *testing.T) {
	// An omitted field must stay empty so the service layer can tell it apart
	// from an explicit value and fall back to the existing user's data. The
	// old FromValue helpers coerced an empty value into a default, destroying
	// that distinction.
	request := api.UpdateUserRequest{
		Id:            "user-1",
		RunescapeName: "Jester",
	}

	got := User{}.FromUpdateRequest(request)

	if got.TrackingStatus != "" {
		t.Fatalf("expected an omitted TrackingStatus to remain empty, got %q", got.TrackingStatus)
	}
	if got.AccountType != "" {
		t.Fatalf("expected an omitted AccountType to remain empty, got %q", got.AccountType)
	}
}

func TestFromUpdateRequestPreservesExplicitTrackingStatusAndAccountType(t *testing.T) {
	request := api.UpdateUserRequest{
		Id:             "user-1",
		RunescapeName:  "Jester",
		TrackingStatus: api.TrackingStatusDisabled,
		AccountType:    api.AccountTypeIronman,
	}

	got := User{}.FromUpdateRequest(request)

	if got.TrackingStatus != TrackingStatusDisabled {
		t.Fatalf("expected the explicit TrackingStatus to carry through, got %q", got.TrackingStatus)
	}
	if got.AccountType != AccountTypeIronman {
		t.Fatalf("expected the explicit AccountType to carry through, got %q", got.AccountType)
	}
}
