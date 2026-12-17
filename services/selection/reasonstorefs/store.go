// Package reasonstorefs stores immutable skip evidence in an existing private
// directory. The caller must exclusively control its contents and keep the
// directory and its ancestors durably in place. The local filesystem must
// support atomic no-replace hard links, file sync, and directory sync, and
// its storage device must honor those operations. Failed sync fails closed.
// Network filesystems, Windows, and hardware power loss are untested.
// A stopped writer may leave an unreferenced .pending-* file.
package reasonstorefs

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	ev "github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

type Store struct {
	dir string
	// Tests interrupt Save on either side of the atomic link.
	checkpoint func(published bool) error
}

var _ ev.Store = (*Store)(nil)

// Open opens a store over a caller-provided directory. It creates no records.
func Open(dir string) (*Store, error) {
	path, err := filepath.Abs(dir)
	if err != nil || dir == "" {
		return nil, fmt.Errorf("%w: invalid store path", ev.ErrFullSuite)
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("%w: store directory unavailable", ev.ErrFullSuite)
	}
	return &Store{dir: path}, nil
}

type batch struct {
	Decision ev.DecisionID
	Reasons  map[ev.TestID]ev.Reason
}

func (s *Store) path(id ev.DecisionID) string {
	return filepath.Join(s.dir, fmt.Sprintf("%x.batch", sha256.Sum256([]byte(id))))
}

func (s *Store) Save(id ev.DecisionID, omitted []ev.TestID, reasons map[ev.TestID]ev.Reason) error {
	var validated ev.Memory
	if err := validated.Save(id, omitted, reasons); err != nil {
		return err
	}
	if reasons == nil {
		reasons = map[ev.TestID]ev.Reason{}
	}
	// Go JSON sorts string keys and round-trips all admitted float64 values,
	// including negative zero. Nil scores are omitted by the contract type.
	body, err := json.Marshal(batch{id, reasons})
	if err != nil {
		return fmt.Errorf("%w: encode batch: %v", ev.ErrFullSuite, err)
	}
	sum := sha256.Sum256(body)
	record := append(sum[:], body...)
	if err := s.publish(s.path(id), record); err != nil {
		return fmt.Errorf("%w: publish batch: %v", ev.ErrFullSuite, err)
	}
	return nil
}

func (s *Store) publish(path string, record []byte) error {
	tmp, err := os.CreateTemp(s.dir, ".pending-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(record)
	if err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if s.checkpoint != nil {
		if err := s.checkpoint(false); err != nil {
			return err
		}
	}
	if err := os.Link(tmp.Name(), path); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return err
		}
		existing, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(existing, record) {
			return errors.New("conflicting or corrupt stored batch")
		}
	}
	if s.checkpoint != nil {
		if err := s.checkpoint(true); err != nil {
			return err
		}
	}
	// Every linked inode was synced before publication. Matching bytes alone
	// do not establish that a previous publisher synced the directory.
	dir, err := os.Open(s.dir)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func (s *Store) Lookup(id ev.DecisionID, test ev.TestID) (ev.Reason, error) {
	record, err := os.ReadFile(s.path(id))
	if err != nil {
		return ev.Reason{}, fmt.Errorf("%w: read batch: %v", ev.ErrFullSuite, err)
	}
	if len(record) < sha256.Size {
		return ev.Reason{}, fmt.Errorf("%w: truncated batch", ev.ErrFullSuite)
	}
	body := record[sha256.Size:]
	sum := sha256.Sum256(body)
	var b batch
	if !bytes.Equal(sum[:], record[:sha256.Size]) || json.Unmarshal(body, &b) != nil || b.Decision != id || b.Reasons == nil {
		return ev.Reason{}, fmt.Errorf("%w: invalid batch", ev.ErrFullSuite)
	}
	// Unmarshal can discard or merge fields. Require the entire batch to
	// match the exact encoding Save writes before serving any one reason.
	canonical, err := json.Marshal(b)
	if err != nil || !bytes.Equal(body, canonical) {
		return ev.Reason{}, fmt.Errorf("%w: noncanonical batch", ev.ErrFullSuite)
	}
	ids := make([]ev.TestID, 0, len(b.Reasons))
	for key := range b.Reasons {
		ids = append(ids, key)
	}
	var validated ev.Memory
	if err := validated.Save(id, ids, b.Reasons); err != nil {
		return ev.Reason{}, err
	}
	return validated.Lookup(id, test)
}
