package checkpoint_test

import (
	"github.com/sumce/MihomoWrt/backend/internal/adapters/checkpoint"
	"github.com/sumce/MihomoWrt/backend/internal/application"
	"os"
	"testing"
)

func TestCorruptOrFutureStateCannotSilentlyReset(t *testing.T) {
	name := t.TempDir() + "/demo.json"
	f := checkpoint.File(name)
	for _, raw := range []string{`{"Format":1`, `{"Format":2}`, `{"Format":1,"future":42}`, `{"Format":1}{}`} {
		if err := os.WriteFile(name, []byte(raw), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Load(); err == nil {
			t.Fatal("accepted unknown checkpoint")
		}
	}
	if err := f.Save(application.Checkpoint{Format: 1}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(name)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("checkpoint not private")
	}
}
