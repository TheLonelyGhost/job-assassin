package store

import "github.com/thelonelyghost/job-assassin/internal/domain"

// Storer defines the persistence contract for resumes and applications.
type Storer interface {
	GetMasterResume() (*domain.MasterResume, error)
	PutMasterResume(r *domain.MasterResume) error
	ListApplications() ([]*domain.Application, error)
	GetApplication(id string) (*domain.Application, error)
	CreateApplication(a *domain.Application) error
	UpdateApplication(a *domain.Application) error
	DeleteApplication(id string) error
}
