package store

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/thelonelyghost/job-assassin/internal/domain"
)

func newTestStore(t *testing.T) *FlatFileStore {
	t.Helper()
	dir := t.TempDir()
	appsDir := dir + "/applications"
	if err := os.MkdirAll(appsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	return NewFlatFileStore(dir)
}

func TestMasterResume_NotFound(t *testing.T) {
	s := newTestStore(t)
	_, err := s.GetMasterResume()
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMasterResume_PutGet(t *testing.T) {
	s := newTestStore(t)
	r := &domain.MasterResume{}
	if err := s.PutMasterResume(r); err != nil {
		t.Fatalf("PutMasterResume: %v", err)
	}
	got, err := s.GetMasterResume()
	if err != nil {
		t.Fatalf("GetMasterResume: %v", err)
	}
	if got == nil {
		t.Error("expected non-nil resume")
	}
}

func TestCreateApplication(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC()
	a := &domain.Application{
		JDURL:     "https://example.com",
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.CreateApplication(a); err != nil {
		t.Fatalf("CreateApplication: %v", err)
	}
	if a.ID == "" {
		t.Error("expected ID to be set")
	}
}

func TestListApplications_Empty(t *testing.T) {
	s := newTestStore(t)
	apps, err := s.ListApplications()
	if err != nil {
		t.Fatalf("ListApplications: %v", err)
	}
	if len(apps) != 0 {
		t.Errorf("expected 0 apps, got %d", len(apps))
	}
}

func TestListApplications_Multiple(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC()
	for range 3 {
		a := &domain.Application{JDURL: "https://example.com", CreatedAt: now, UpdatedAt: now}
		if err := s.CreateApplication(a); err != nil {
			t.Fatal(err)
		}
	}
	apps, err := s.ListApplications()
	if err != nil {
		t.Fatalf("ListApplications: %v", err)
	}
	if len(apps) != 3 {
		t.Errorf("expected 3 apps, got %d", len(apps))
	}
}

func TestGetApplication_NotFound(t *testing.T) {
	s := newTestStore(t)
	_, err := s.GetApplication("nonexistent")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestUpdateApplication(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC()
	a := &domain.Application{JDURL: "https://example.com", CreatedAt: now, UpdatedAt: now}
	_ = s.CreateApplication(a)
	a.JDURL = "https://updated.com"
	if err := s.UpdateApplication(a); err != nil {
		t.Fatalf("UpdateApplication: %v", err)
	}
	got, _ := s.GetApplication(a.ID)
	if got.JDURL != "https://updated.com" {
		t.Errorf("expected updated URL, got %q", got.JDURL)
	}
}

func TestDeleteApplication(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC()
	a := &domain.Application{JDURL: "https://example.com", CreatedAt: now, UpdatedAt: now}
	_ = s.CreateApplication(a)
	if err := s.DeleteApplication(a.ID); err != nil {
		t.Fatalf("DeleteApplication: %v", err)
	}
	_, err := s.GetApplication(a.ID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestDeleteApplication_NotFound(t *testing.T) {
	s := newTestStore(t)
	err := s.DeleteApplication("nonexistent")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestUpdateApplication_NotFound(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC()
	a := &domain.Application{ID: "nonexistent", JDURL: "https://example.com", CreatedAt: now, UpdatedAt: now}
	err := s.UpdateApplication(a)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestListApplications_NoDirReturnsEmpty(t *testing.T) {
	dir := t.TempDir()
	s := NewFlatFileStore(dir)
	apps, err := s.ListApplications()
	if err != nil {
		t.Fatalf("ListApplications: %v", err)
	}
	if len(apps) != 0 {
		t.Errorf("expected 0 apps, got %d", len(apps))
	}
}
