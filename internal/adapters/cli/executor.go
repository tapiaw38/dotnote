package cli

import (
	"context"
	"errors"
	"os"
	"time"

	"dotnote/internal/adapters/integrations/commandclient"
	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
)

type Executor struct {
	profile config.Profile
	client  commandclient.Client
}

func NewExecutor(profile config.Profile) *Executor {
	return &Executor{profile: profile, client: commandclient.New(profile.Dir)}
}

func (e *Executor) Call(ctx context.Context, request commandclient.Request) (commandclient.Response, error) {
	info, err := os.Stat(e.profile.Dir)
	if errors.Is(err, os.ErrNotExist) || (err == nil && !info.IsDir()) {
		return commandclient.Response{}, bootstrap.ErrProfileNotInitialized
	}
	if err != nil {
		return commandclient.Response{}, err
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		response, err := e.client.Call(ctx, request)
		if !errors.Is(err, commandclient.ErrUnavailable) {
			return response, err
		}
		lock, err := e.profile.TryAcquireExistingLock()
		if err == nil {
			response, callErr := e.callLocal(ctx, request)
			closeErr := lock.Close()
			return response, errors.Join(callErr, closeErr)
		}
		if !errors.Is(err, config.ErrProfileInUse) || time.Now().After(deadline) {
			return commandclient.Response{}, err
		}
		timer := time.NewTimer(50 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return commandclient.Response{}, ctx.Err()
		case <-timer.C:
		}
	}
}

func (e *Executor) callLocal(ctx context.Context, request commandclient.Request) (commandclient.Response, error) {
	handler, closeLibrary, err := bootstrap.OpenCommand(ctx, e.profile)
	if err != nil {
		return commandclient.Response{}, err
	}
	response, callErr := handler.Call(ctx, request)
	return response, errors.Join(callErr, closeLibrary())
}
