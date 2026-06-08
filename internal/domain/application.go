package domain

import "time"

// Phase represents a stage in the job application lifecycle.
type Phase string

const (
	// PhaseSpotted indicates the job has been identified.
	PhaseSpotted Phase = "spotted"
	// PhaseApplied indicates an application has been submitted.
	PhaseApplied Phase = "applied"
	// PhaseScreening indicates the application is under initial review.
	PhaseScreening Phase = "screening"
	// PhaseInterview indicates the candidate is in the interview stage.
	PhaseInterview Phase = "interview"
	// PhaseOffer indicates an offer has been extended.
	PhaseOffer Phase = "offer"
)

// Phases tracks the timestamps of each application stage.
type Phases struct {
	SpottedAt   *time.Time `json:"spotted_at,omitempty"`
	AppliedAt   *time.Time `json:"applied_at,omitempty"`
	ScreeningAt *time.Time `json:"screening_at,omitempty"`
	InterviewAt *time.Time `json:"interview_at,omitempty"`
	OfferAt     *time.Time `json:"offer_at,omitempty"`
	AcceptedAt  *time.Time `json:"accepted_at,omitempty"`
	RejectedAt  *time.Time `json:"rejected_at,omitempty"`
}

// Application represents a tracked job application with its lifecycle.
type Application struct {
	ID          string       `json:"id"`
	JDURL       string       `json:"jd_url"`
	Resume      *JSONResume  `json:"resume,omitempty"`
	Phases      Phases       `json:"phases"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	JDAnalysis  *JDAnalysis  `json:"jd_analysis,omitempty"`
	ResumeScore *ResumeScore `json:"resume_score,omitempty"`
}

func (a *Application) isTerminal() bool {
	return a.Phases.AcceptedAt != nil || a.Phases.RejectedAt != nil
}

// Advance moves the application to the next phase in the lifecycle.
func (a *Application) Advance() error {
	if a.isTerminal() {
		return ErrInvalidTransition
	}
	now := time.Now().UTC()
	switch {
	case a.Phases.SpottedAt == nil:
		a.Phases.SpottedAt = &now
	case a.Phases.AppliedAt == nil:
		a.Phases.AppliedAt = &now
	case a.Phases.ScreeningAt == nil:
		a.Phases.ScreeningAt = &now
	case a.Phases.InterviewAt == nil:
		a.Phases.InterviewAt = &now
	case a.Phases.OfferAt == nil:
		a.Phases.OfferAt = &now
	default:
		return ErrInvalidTransition
	}
	a.UpdatedAt = now
	return nil
}

// Accept marks the application as accepted (requires offer phase).
func (a *Application) Accept() error {
	if a.isTerminal() {
		return ErrInvalidTransition
	}
	if a.Phases.OfferAt == nil {
		return ErrInvalidTransition
	}
	now := time.Now().UTC()
	a.Phases.AcceptedAt = &now
	a.UpdatedAt = now
	return nil
}

// Reject marks the application as rejected (requires applied phase).
func (a *Application) Reject() error {
	if a.isTerminal() {
		return ErrInvalidTransition
	}
	if a.Phases.AppliedAt == nil {
		return ErrInvalidTransition
	}
	now := time.Now().UTC()
	a.Phases.RejectedAt = &now
	a.UpdatedAt = now
	return nil
}
