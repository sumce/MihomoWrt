// Package checkpoint persists the small, non-secret demo model only.
package checkpoint

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/sumce/MihomoWrt/backend/internal/application"
)

type File string

const limit = 1 << 20

func (f File) Load() (application.Checkpoint, error) {
	var state application.Checkpoint
	file, err := os.Open(string(f))
	if err != nil {
		return state, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || len(data) > limit {
		return state, application.ErrSave
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(&state) != nil || d.Decode(new(any)) != io.EOF || state.Format != 1 {
		return state, errors.New("invalid checkpoint")
	}
	return state, nil
}

// Save commits by same-directory rename. Directory sync and flash durability
// belong to the production journal, not this single-process development store.
func (f File) Save(s application.Checkpoint) error {
	dir := filepath.Dir(string(f))
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil || len(b) > limit {
		return application.ErrSave
	}
	tmp, err := os.CreateTemp(dir, ".candidate-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(b); err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), string(f))
}
