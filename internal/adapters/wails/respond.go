package wailsadapter

import (
	"context"
	"encoding/json"
	"errors"

	apperrors "dotnote/internal/platform/errors"
)

type operation[T any] func(context.Context) (T, apperrors.ApplicationError)

func respond[T any](access *profileAccess, run operation[T]) (T, error) {
	var none T
	ctx := access.context()
	if err := access.check(); err != nil {
		return none, reject(ctx, err)
	}
	output, err := run(ctx)
	if err != nil {
		return none, reject(ctx, err)
	}
	return output, nil
}

func respondOpen[T any](access *profileAccess, run operation[T]) (T, error) {
	var none T
	ctx := access.context()
	output, err := run(ctx)
	if err != nil {
		return none, reject(ctx, err)
	}
	return output, nil
}

func reject(ctx context.Context, err apperrors.ApplicationError) error {
	err.Log(ctx)
	encoded, marshalErr := json.Marshal(err)
	if marshalErr != nil {
		return marshalErr
	}
	return errors.New(string(encoded))
}
