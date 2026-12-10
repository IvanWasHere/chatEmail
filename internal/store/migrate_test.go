package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLegacyDatabaseIsMigrated(t *testing.T) {
	dir := t.TempDir()
	// Create a database under the old name, with a row in it.
	st, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting("probe", "kept"); err != nil {
		t.Fatal(err)
	}
	st.Close()
	for _, suf := range []string{"", "-wal", "-shm"} {
		if _, err := os.Stat(filepath.Join(dir, "chatmail.db"+suf)); err == nil {
			if err := os.Rename(filepath.Join(dir, "chatmail.db"+suf), filepath.Join(dir, "mintmail.db"+suf)); err != nil {
				t.Fatal(err)
			}
		}
	}
	st, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if got := st.GetSetting("probe", ""); got != "kept" {
		t.Fatalf("legacy data not migrated, got %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "mintmail.db")); !os.IsNotExist(err) {
		t.Fatal("legacy file still present")
	}
}
