package store

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/thelonelyghost/job-assassin/internal/domain"
)

// FlatFileStore implements Storer using the local filesystem.
type FlatFileStore struct {
	dataDir string
}

// NewFlatFileStore creates a new FlatFileStore rooted at dataDir.
func NewFlatFileStore(dataDir string) *FlatFileStore {
	return &FlatFileStore{dataDir: dataDir}
}

func atomicWrite(path string, v interface{}) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := f.Name()
	defer func() {
		_ = f.Close()
		_ = os.Remove(tmpName)
	}()
	if err := json.NewEncoder(f).Encode(v); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func newUUID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%12x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func (s *FlatFileStore) resumePath() string {
	return filepath.Join(s.dataDir, "master-resume.json")
}

func (s *FlatFileStore) appsDir() string {
	return filepath.Join(s.dataDir, "applications")
}

func (s *FlatFileStore) appPath(id string) string {
	return filepath.Join(s.appsDir(), id+".json")
}

// GetMasterResume reads the master resume from disk.
func (s *FlatFileStore) GetMasterResume() (*domain.MasterResume, error) {
	f, err := os.Open(s.resumePath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var r domain.MasterResume
	if err := json.NewDecoder(f).Decode(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

// PutMasterResume writes the master resume to disk atomically.
func (s *FlatFileStore) PutMasterResume(r *domain.MasterResume) error {
	return atomicWrite(s.resumePath(), r)
}

// CreateApplication persists a new application with a generated UUID.
func (s *FlatFileStore) CreateApplication(a *domain.Application) error {
	id, err := newUUID()
	if err != nil {
		return err
	}
	a.ID = id
	return atomicWrite(s.appPath(id), a)
}

// ListApplications returns all applications from the applications directory.
func (s *FlatFileStore) ListApplications() ([]*domain.Application, error) {
	entries, err := os.ReadDir(s.appsDir())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []*domain.Application{}, nil
		}
		return nil, err
	}
	var apps []*domain.Application
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".json")
		app, err := s.GetApplication(id)
		if err != nil {
			return nil, err
		}
		apps = append(apps, app)
	}
	if apps == nil {
		return []*domain.Application{}, nil
	}
	return apps, nil
}

// GetApplication reads a single application by its ID.
func (s *FlatFileStore) GetApplication(id string) (*domain.Application, error) {
	f, err := os.Open(s.appPath(id))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var a domain.Application
	if err := json.NewDecoder(f).Decode(&a); err != nil {
		return nil, err
	}
	return &a, nil
}

// UpdateApplication overwrites an existing application record.
func (s *FlatFileStore) UpdateApplication(a *domain.Application) error {
	if _, err := s.GetApplication(a.ID); err != nil {
		return err
	}
	return atomicWrite(s.appPath(a.ID), a)
}

// DeleteApplication removes an application file by its ID.
func (s *FlatFileStore) DeleteApplication(id string) error {
	err := os.Remove(s.appPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return domain.ErrNotFound
	}
	return err
}
