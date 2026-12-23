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

func TestMessageStatusDefaultsToEnabled(t *testing.T) {
	if got := MessageStatusFromValue(""); got != MessageStatusEnabled {
		t.Fatalf("expected a missing status to read as enabled, got %q", got)
	}
	if got := MessageStatusFromValue("NONSENSE"); got != MessageStatusEnabled {
		t.Fatalf("expected an unknown status to read as enabled, got %q", got)
	}
	if got := MessageStatusFromValue("DISABLED"); got != MessageStatusDisabled {
		t.Fatalf("expected DISABLED to be honoured, got %q", got)
	}
}

func TestExistingUsersWithoutAStatusStayEnabled(t *testing.T) {
	// Documents written before the field existed decode with an empty string.
	user := User{}.FromData(UserData{Id: "u1", RunescapeName: "Jester"})

	if user.MessageStatus != MessageStatusEnabled {
		t.Fatalf("expected a user predating the field to keep receiving messages, got %q", user.MessageStatus)
	}
}

func TestUpdateRequestLeavesStatusUnsetWhenOmitted(t *testing.T) {
	// An omitted status must stay empty so the service can tell it apart from
	// an explicit value and preserve what is stored.
	updated := User{}.FromUpdateRequest(api.UpdateUserRequest{Id: "u1", RunescapeName: "Jester"})

	if updated.MessageStatus != "" {
		t.Fatalf("expected an omitted status to stay unset, got %q", updated.MessageStatus)
	}
}

func TestUpdateRequestCarriesAnExplicitStatus(t *testing.T) {
	updated := User{}.FromUpdateRequest(api.UpdateUserRequest{
		Id:            "u1",
		RunescapeName: "Jester",
		MessageStatus: api.MessageStatusDisabled,
	})

	if updated.MessageStatus != MessageStatusDisabled {
		t.Fatalf("expected an explicit status to carry through, got %q", updated.MessageStatus)
	}
}

func TestApiUserReportsWhetherMessagesAreEnabled(t *testing.T) {
	enabled := api.User{MessageStatus: api.MessageStatusEnabled}
	disabled := api.User{MessageStatus: api.MessageStatusDisabled}
	legacy := api.User{}

	if !enabled.AreMessagesEnabled() {
		t.Fatal("expected an enabled user to receive messages")
	}
	if disabled.AreMessagesEnabled() {
		t.Fatal("expected a disabled user to be silenced")
	}
	if !legacy.AreMessagesEnabled() {
		t.Fatal("expected a user with no status set to default to receiving messages")
	}
}
