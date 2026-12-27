package agentsettings

import (
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomTemplateSettingDefaultsOffAndPersists(t *testing.T) {
	for name, restore := range map[string]bool{"without restore": false, "with restore": true} {
		t.Run(name, func(t *testing.T) {
			profile := t.TempDir()
			path := filepath.Join(profile, "agent-bridge-settings.json")
			require.NoError(t, os.WriteFile(path, []byte(`{"restoreOnLaunch":true,"enabled":true,"books":["b"],"writes":true}`), 0600))
			store := New(profile)
			old, err := store.Load()
			require.NoError(t, err)
			assert.False(t, old.ShareCustomTemplates)
			old.RestoreOnLaunch = restore
			old.ShareCustomTemplates = true
			require.NoError(t, store.Save(old))
			next, err := New(profile).Load()
			require.NoError(t, err)
			assert.True(t, next.ShareCustomTemplates)
			assert.Equal(t, restore, next.RestoreOnLaunch)
			if !restore {
				assert.False(t, next.Enabled)
				assert.Empty(t, next.Books)
			}
			next.ShareCustomTemplates = false
			require.NoError(t, store.Save(next))
			last, err := store.Load()
			require.NoError(t, err)
			assert.False(t, last.ShareCustomTemplates)
		})
	}
}

func TestMutedSoundSurvivesWithoutRestore(t *testing.T) {
	for _, restore := range []bool{false, true} {
		s := New(t.TempDir())
		if err := s.Save(domain.AgentSettings{RestoreOnLaunch: restore, MuteConnectionSound: true, MuteProposalSound: true}); err != nil {
			t.Fatal(err)
		}
		if got, err := s.Load(); err != nil || !got.MuteConnectionSound || !got.MuteProposalSound {
			t.Fatalf("restore=%v: %+v %v", restore, got, err)
		}
	}
}
