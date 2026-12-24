package user

import (
	"context"
	"errors"

	"github.com/ctfloyd/hazelmere-api/src/internal/database"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/google/uuid"
)

var ErrUserGeneric = errors.New("an service_error occurred while performing the user operation")
var ErrUserNotFound = errors.New("user not found")
var ErrUserValidation = errors.New("user is invalid")
var ErrRunescapeNameTracked = errors.New("runescape name tracked")

type UserService interface {
	GetUserById(ctx context.Context, id string) (User, error)
	GetAllUsers(ctx context.Context) ([]User, error)
	CreateUser(ctx context.Context, user User) (User, error)
	UpdateUser(ctx context.Context, user User) (User, error)
	DeleteUser(ctx context.Context, id string) (User, error)
}

type userService struct {
	monitor    *monitor.Monitor
	validator  UserValidator
	repository UserRepository
}

func NewUserService(mon *monitor.Monitor, repository UserRepository, validator UserValidator) UserService {
	return &userService{
		monitor:    mon,
		validator:  validator,
		repository: repository,
	}
}

func (us *userService) GetUserById(ctx context.Context, id string) (User, error) {
	ctx, span := us.monitor.StartSpan(ctx, "userService.GetUserById")
	defer span.End()

	data, err := us.repository.GetUserById(ctx, id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return User{}, ErrUserNotFound
		}

		return User{}, errors.Join(ErrUserGeneric, err)
	}
	return User{}.FromData(data), nil
}

func (us *userService) GetAllUsers(ctx context.Context) ([]User, error) {
	ctx, span := us.monitor.StartSpan(ctx, "userService.GetAllUsers")
	defer span.End()

	data, err := us.repository.GetAllUsers(ctx)
	if err != nil {
		return []User{}, errors.Join(ErrUserGeneric, err)
	}

	users := User{}.ManyFromData(data)
	active := make([]User, 0, len(users))
	for _, u := range users {
		if u.TrackingStatus == TrackingStatusDisabled {
			continue
		}
		active = append(active, u)
	}
	return active, nil
}

func (us *userService) CreateUser(ctx context.Context, user User) (User, error) {
	ctx, span := us.monitor.StartSpan(ctx, "userService.CreateUser")
	defer span.End()

	user.Id = uuid.New().String()

	// Every user must have a channel to post updates to. When the caller does
	// not specify one, fall back to the shared default channel.
	if user.DiscordChannelId == "" {
		user.DiscordChannelId = api.DefaultDiscordChannelId
	}

	if user.MessageStatus == "" {
		user.MessageStatus = MessageStatusEnabled
	}

	err := us.validator.ValidateUser(user)
	if err != nil {
		return User{}, errors.Join(ErrUserValidation, err)
	}

	_, err = us.repository.GetUserByRunescapeName(ctx, user.RunescapeName)
	if err == nil {
		return User{}, ErrRunescapeNameTracked
	} else {
		if !errors.Is(err, database.ErrNotFound) {
			return User{}, errors.Join(ErrUserGeneric, err)
		}
	}

	data, err := us.repository.CreateUser(ctx, user.ToData())
	if err != nil {
		return User{}, errors.Join(ErrUserGeneric, err)
	}

	return User{}.FromData(data), nil
}

func (us *userService) UpdateUser(ctx context.Context, user User) (User, error) {
	ctx, span := us.monitor.StartSpan(ctx, "userService.UpdateUser")
	defer span.End()

	existing, err := us.GetUserById(ctx, user.Id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return User{}, ErrUserNotFound
		}
		return User{}, errors.Join(ErrUserGeneric, err)
	}

	// Preserve the user's existing channel when the update omits one, so a
	// partial update never blanks out where their messages are sent.
	if user.DiscordChannelId == "" {
		user.DiscordChannelId = existing.DiscordChannelId
	}
	if user.RunescapeName == "" {
		user.RunescapeName = existing.RunescapeName
	}
	if user.TrackingStatus == "" {
		user.TrackingStatus = existing.TrackingStatus
	}
	if user.AccountType == "" {
		user.AccountType = existing.AccountType
	}

	if user.MessageStatus == "" {
		user.MessageStatus = existing.MessageStatus
	}

	err = us.validator.ValidateUser(user)
	if err != nil {
		return User{}, errors.Join(ErrUserValidation, err)
	}

	existingUser, err := us.repository.GetUserByRunescapeName(ctx, user.RunescapeName)
	if err != nil {
		if !errors.Is(err, database.ErrNotFound) {
			return User{}, errors.Join(ErrUserGeneric, err)
		}
	} else if existingUser.Id != user.Id {
		return User{}, ErrRunescapeNameTracked
	}

	data, err := us.repository.UpdateUser(ctx, user.ToData())
	if err != nil {
		return User{}, errors.Join(ErrUserGeneric, err)
	}

	return User{}.FromData(data), nil
}

func (us *userService) DeleteUser(ctx context.Context, id string) (User, error) {
	ctx, span := us.monitor.StartSpan(ctx, "userService.DeleteUser")
	defer span.End()

	existing, err := us.GetUserById(ctx, id)
	if err != nil {
		return User{}, err
	}

	existing.TrackingStatus = TrackingStatusDisabled

	data, err := us.repository.UpdateUser(ctx, existing.ToData())
	if err != nil {
		return User{}, errors.Join(ErrUserGeneric, err)
	}

	return User{}.FromData(data), nil
}
