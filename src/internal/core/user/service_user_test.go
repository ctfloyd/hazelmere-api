package user

import (
	"context"
	"testing"

	"github.com/ctfloyd/hazelmere-api/src/internal/database"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
)

type fakeUserRepository struct {
	usersById map[string]UserData
}

func newFakeUserRepository(existing ...UserData) *fakeUserRepository {
	repo := &fakeUserRepository{usersById: make(map[string]UserData)}
	for _, u := range existing {
		repo.usersById[u.Id] = u
	}
	return repo
}

func (r *fakeUserRepository) GetUserById(_ context.Context, id string) (UserData, error) {
	u, ok := r.usersById[id]
	if !ok {
		return UserData{}, database.ErrNotFound
	}
	return u, nil
}

func (r *fakeUserRepository) GetUserByRunescapeName(_ context.Context, runescapeName string) (UserData, error) {
	for _, u := range r.usersById {
		if u.RunescapeName == runescapeName {
			return u, nil
		}
	}
	return UserData{}, database.ErrNotFound
}

func (r *fakeUserRepository) GetAllUsers(_ context.Context) ([]UserData, error) {
	users := make([]UserData, 0, len(r.usersById))
	for _, u := range r.usersById {
		users = append(users, u)
	}
	return users, nil
}

func (r *fakeUserRepository) GetUsersWithTrackingEnabled(_ context.Context) ([]UserData, error) {
	return r.GetAllUsers(context.Background())
}

func (r *fakeUserRepository) CountUsersWithTrackingEnabled(_ context.Context) (int64, error) {
	return int64(len(r.usersById)), nil
}

func (r *fakeUserRepository) CreateUser(_ context.Context, u UserData) (UserData, error) {
	r.usersById[u.Id] = u
	return u, nil
}

func (r *fakeUserRepository) UpdateUser(_ context.Context, u UserData) (UserData, error) {
	r.usersById[u.Id] = u
	return u, nil
}

type noopUserValidator struct{}

func (noopUserValidator) ValidateUser(User) error { return nil }

func newTestUserService(existing ...UserData) (UserService, *fakeUserRepository) {
	repo := newFakeUserRepository(existing...)
	mon := monitor.New(hz_logger.NewZeroLogAdapater(hz_logger.LogLevelError))
	return NewUserService(mon, repo, noopUserValidator{}), repo
}

func TestUpdateUserPreservesOmittedFields(t *testing.T) {
	existing := UserData{
		Id:               "user-1",
		RunescapeName:    "Jester",
		TrackingStatus:   string(TrackingStatusEnabled),
		AccountType:      string(AccountTypeIronman),
		DiscordChannelId: "channel-1",
	}

	service, _ := newTestUserService(existing)

	update := User{Id: "user-1"}

	got, err := service.UpdateUser(context.Background(), update)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.RunescapeName != existing.RunescapeName {
		t.Fatalf("expected RunescapeName to be preserved, got %q", got.RunescapeName)
	}
	if string(got.TrackingStatus) != existing.TrackingStatus {
		t.Fatalf("expected TrackingStatus to be preserved, got %q", got.TrackingStatus)
	}
	if string(got.AccountType) != existing.AccountType {
		t.Fatalf("expected AccountType to be preserved, got %q", got.AccountType)
	}
	if got.DiscordChannelId != existing.DiscordChannelId {
		t.Fatalf("expected DiscordChannelId to be preserved, got %q", got.DiscordChannelId)
	}
}

func TestUpdateUserAppliesExplicitFields(t *testing.T) {
	existing := UserData{
		Id:               "user-1",
		RunescapeName:    "Jester",
		TrackingStatus:   string(TrackingStatusEnabled),
		AccountType:      string(AccountTypeIronman),
		DiscordChannelId: "channel-1",
	}

	service, _ := newTestUserService(existing)

	update := User{
		Id:               "user-1",
		RunescapeName:    "NewName",
		TrackingStatus:   TrackingStatusDisabled,
		AccountType:      AccountTypeHardcoreIronman,
		DiscordChannelId: "channel-2",
	}

	got, err := service.UpdateUser(context.Background(), update)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.RunescapeName != "NewName" {
		t.Fatalf("expected the explicit RunescapeName to apply, got %q", got.RunescapeName)
	}
	if got.TrackingStatus != TrackingStatusDisabled {
		t.Fatalf("expected the explicit TrackingStatus to apply, got %q", got.TrackingStatus)
	}
	if got.AccountType != AccountTypeHardcoreIronman {
		t.Fatalf("expected the explicit AccountType to apply, got %q", got.AccountType)
	}
	if got.DiscordChannelId != "channel-2" {
		t.Fatalf("expected the explicit DiscordChannelId to apply, got %q", got.DiscordChannelId)
	}
}
