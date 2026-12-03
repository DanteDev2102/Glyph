package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckDestination(t *testing.T) {
	dir := t.TempDir()

	empty := filepath.Join(dir, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}

	full := filepath.Join(dir, "full")
	if err := os.Mkdir(full, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(full, "f"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		path    string
		wantErr bool
	}{
		{filepath.Join(dir, "app"), false},
		{empty, false},
		{full, true},
		{file, true},
	}

	for _, c := range cases {
		err := checkDestination(c.path)
		if (err != nil) != c.wantErr {
			t.Errorf("checkDestination(%q) error = %v, wantErr %v", c.path, err, c.wantErr)
		}
	}
}
