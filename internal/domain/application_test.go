package domain

import (
	"errors"
	"testing"
	"time"
)

func newApp() *Application {
	now := time.Now().UTC()
	return &Application{
		ID:        "test-id",
		JDURL:     "https://example.com/job",
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestAdvance_FullSequence(t *testing.T) {
	a := newApp()
	phases := []struct {
		name  string
		check func() bool
	}{
		{"spotted", func() bool { return a.Phases.SpottedAt != nil }},
		{"applied", func() bool { return a.Phases.AppliedAt != nil }},
		{"screening", func() bool { return a.Phases.ScreeningAt != nil }},
		{"interview", func() bool { return a.Phases.InterviewAt != nil }},
		{"offer", func() bool { return a.Phases.OfferAt != nil }},
	}
	for _, p := range phases {
		if err := a.Advance(); err != nil {
			t.Fatalf("Advance() to %s: unexpected error: %v", p.name, err)
		}
		if !p.check() {
			t.Errorf("expected %s phase to be set", p.name)
		}
	}
}

func TestAdvance_PastOffer_Errors(t *testing.T) {
	a := newApp()
	for range 5 {
		_ = a.Advance()
	}
	if err := a.Advance(); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition after offer, got %v", err)
	}
}

func TestAdvance_FromTerminal_Errors(t *testing.T) {
	a := newApp()
	for range 5 {
		_ = a.Advance()
	}
	_ = a.Accept()
	if err := a.Advance(); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition from accepted, got %v", err)
	}
}

func TestAccept_FromOffer(t *testing.T) {
	a := newApp()
	for range 5 {
		_ = a.Advance()
	}
	if err := a.Accept(); err != nil {
		t.Fatalf("Accept() unexpected error: %v", err)
	}
	if a.Phases.AcceptedAt == nil {
		t.Error("expected AcceptedAt to be set")
	}
}

func TestAccept_WithoutOffer_Errors(t *testing.T) {
	a := newApp()
	_ = a.Advance()
	if err := a.Accept(); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition without offer, got %v", err)
	}
}

func TestAccept_AlreadyTerminal_Errors(t *testing.T) {
	a := newApp()
	for range 5 {
		_ = a.Advance()
	}
	_ = a.Accept()
	if err := a.Accept(); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition when already accepted, got %v", err)
	}
}

func TestReject_FromApplied(t *testing.T) {
	a := newApp()
	_ = a.Advance()
	_ = a.Advance()
	if err := a.Reject(); err != nil {
		t.Fatalf("Reject() unexpected error: %v", err)
	}
	if a.Phases.RejectedAt == nil {
		t.Error("expected RejectedAt to be set")
	}
}

func TestReject_FromSpottedOnly_Errors(t *testing.T) {
	a := newApp()
	_ = a.Advance()
	if err := a.Reject(); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition from spotted only, got %v", err)
	}
}

func TestReject_AlreadyTerminal_Errors(t *testing.T) {
	a := newApp()
	for range 5 {
		_ = a.Advance()
	}
	_ = a.Accept()
	if err := a.Reject(); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition when already accepted, got %v", err)
	}
}

func TestTerminalExclusivity(t *testing.T) {
	a := newApp()
	for range 5 {
		_ = a.Advance()
	}
	if err := a.Accept(); err != nil {
		t.Fatalf("Accept() unexpected error: %v", err)
	}
	if a.Phases.RejectedAt != nil {
		t.Error("RejectedAt should be nil after Accept")
	}
	if err := a.Reject(); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition after Accept, got %v", err)
	}
}

func TestAccept_CannotAcceptRejected(t *testing.T) {
	a := newApp()
	for range 5 {
		_ = a.Advance()
	}
	_ = a.Reject()
	if err := a.Accept(); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition for rejected application, got %v", err)
	}
}
