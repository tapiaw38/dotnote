package libraryformat

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type validationGolden struct {
	Cases []struct {
		Fixture string `json:"fixture"`
		Valid   bool   `json:"valid"`
		Error   string `json:"error"`
	} `json:"cases"`
}

func TestValidationGolden(t *testing.T) {
	goldBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "golden", "validation.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden validationGolden
	if err := json.Unmarshal(goldBytes, &golden); err != nil {
		t.Fatal(err)
	}
	for _, tc := range golden.Cases {
		t.Run(filepath.Base(tc.Fixture), func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", tc.Fixture))
			if err != nil {
				t.Fatal(err)
			}
			err = ValidateJSON(data)
			if tc.Valid && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
			if !tc.Valid && (err == nil || err.Error() != tc.Error) {
				t.Fatalf("error = %v, want %q", err, tc.Error)
			}
		})
	}
}
