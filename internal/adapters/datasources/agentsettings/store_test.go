package agentsettings

import (
	"dotnote/internal/domain"
	"testing"
)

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
