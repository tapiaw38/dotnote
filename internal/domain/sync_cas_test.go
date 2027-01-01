package domain

import (
	"fmt"
	"math/rand"
	"testing"
)

type syncReplica struct {
	base     Note
	value    Note
	revision int
}

func TestSyncCASReplicasConverge(t *testing.T) {
	for _, count := range []int{2, 3} {
		t.Run(fmt.Sprintf("%d replicas", count), func(t *testing.T) {
			for seed := int64(0); seed < 30; seed++ {
				rng := rand.New(rand.NewSource(seed))
				base := Note{ID: "n", Title: "base", Body: "a\n-\nb\n-\nc\n", Tags: []string{"base"}, Status: NoteStatusActive}
				server := base.Clone()
				version := 1
				replicas := make([]syncReplica, count)
				for i := range replicas {
					replicas[i] = syncReplica{base: base.Clone(), value: base.Clone(), revision: version}
					replicas[i].value.Tags = append(replicas[i].value.Tags, fmt.Sprintf("tag-%d", i))
					replicas[i].value.UpdatedAt = float64(i + 2)
				}
				for round := 0; round < 100; round++ {
					for _, index := range rng.Perm(count) {
						r := &replicas[index]
						if !SyncNoteEqual(r.value, r.base) && r.revision == version {
							server = r.value.Clone()
							version++
							r.base, r.revision = server.Clone(), version
						} else if r.revision != version {
							result := MergeSyncNote(&r.base, &r.value, &server, "unexpected", 10)
							if result.Note == nil || result.Copy != nil {
								t.Fatalf("seed %d: unexpected conflict", seed)
							}
							r.value, r.base, r.revision = result.Note.Clone(), server.Clone(), version
						}
					}
					stable := true
					for _, r := range replicas {
						if r.revision != version || !SyncNoteEqual(r.value, server) || !SyncNoteEqual(r.value, r.base) {
							stable = false
						}
					}
					if stable {
						break
					}
					if round == 99 {
						t.Fatalf("seed %d did not converge", seed)
					}
				}
				if len(server.Tags) != count+1 {
					t.Fatalf("seed %d lost tags %v", seed, server.Tags)
				}
			}
		})
	}
}
