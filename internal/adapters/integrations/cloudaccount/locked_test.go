package cloudaccount

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

type lockedSecrets struct{ memorySecrets }

func (*lockedSecrets) Get(string) (string, error) { return "", errors.New("locked") }

func TestLockedKeyringIsNotShownAsSignedIn(t *testing.T) {
	current := &session{secrets: &lockedSecrets{}, endpoints: domain.CloudEndpoints{AuthURL: "http://127.0.0.1:9", CoreURL: "http://127.0.0.1:9"}}
	_, signedIn := current.Current()
	require.False(t, signedIn)
	_, err := current.rotate(context.Background())
	require.ErrorIs(t, err, ErrKeyring)
}
