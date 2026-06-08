package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/thelonelyghost/job-assassin/internal/domain"
	"github.com/thelonelyghost/job-assassin/internal/store"
)

var errInternal = errors.New("internal error")

type mockStore struct {
	resume       *domain.MasterResume
	applications map[string]*domain.Application
}

func newMockStore() *mockStore {
	return &mockStore{applications: make(map[string]*domain.Application)}
}

func (m *mockStore) GetMasterResume() (*domain.MasterResume, error) {
	if m.resume == nil {
		return nil, domain.ErrNotFound
	}
	return m.resume, nil
}

func (m *mockStore) PutMasterResume(r *domain.MasterResume) error {
	m.resume = r
	return nil
}

func (m *mockStore) ListApplications() ([]*domain.Application, error) {
	var out []*domain.Application
	for _, a := range m.applications {
		out = append(out, a)
	}
	if out == nil {
		return []*domain.Application{}, nil
	}
	return out, nil
}

func (m *mockStore) GetApplication(id string) (*domain.Application, error) {
	a, ok := m.applications[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return a, nil
}

func (m *mockStore) CreateApplication(a *domain.Application) error {
	a.ID = "test-uuid"
	m.applications[a.ID] = a
	return nil
}

func (m *mockStore) UpdateApplication(a *domain.Application) error {
	if _, ok := m.applications[a.ID]; !ok {
		return domain.ErrNotFound
	}
	m.applications[a.ID] = a
	return nil
}

func (m *mockStore) DeleteApplication(id string) error {
	if _, ok := m.applications[id]; !ok {
		return domain.ErrNotFound
	}
	delete(m.applications, id)
	return nil
}

var _ store.Storer = (*mockStore)(nil)

func newTestRouter(s store.Storer) *http.ServeMux {
	mux := http.NewServeMux()
	rh := &resumeHandler{store: s}
	mux.HandleFunc("GET /resume", rh.get)
	mux.HandleFunc("PUT /resume", rh.put)
	ah := &applicationHandler{store: s}
	mux.HandleFunc("GET /applications", ah.list)
	mux.HandleFunc("POST /applications", ah.create)
	mux.HandleFunc("GET /applications/{id}", ah.get)
	mux.HandleFunc("PUT /applications/{id}", ah.update)
	mux.HandleFunc("DELETE /applications/{id}", ah.delete)
	mux.HandleFunc("POST /applications/{id}/advance", ah.advance)
	mux.HandleFunc("POST /applications/{id}/accept", ah.accept)
	mux.HandleFunc("POST /applications/{id}/reject", ah.reject)
	return mux
}

func TestGetResume_NotFound(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	req := httptest.NewRequest("GET", "/resume", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestPutGetResume(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	body, _ := json.Marshal(map[string]interface{}{"basics": map[string]string{"name": "Test"}})
	req := httptest.NewRequest("PUT", "/resume", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	req2 := httptest.NewRequest("GET", "/resume", nil)
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w2.Code)
	}
}

func TestPutResume_BadJSON(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	req := httptest.NewRequest("PUT", "/resume", bytes.NewReader([]byte("{bad json")))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestListApplications_Empty(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	req := httptest.NewRequest("GET", "/applications", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var apps []interface{}
	_ = json.NewDecoder(w.Body).Decode(&apps)
	if len(apps) != 0 {
		t.Errorf("expected empty array, got %d", len(apps))
	}
}

func TestCreateApplication(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	body, _ := json.Marshal(map[string]string{"jd_url": "https://example.com"})
	req := httptest.NewRequest("POST", "/applications", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", w.Code)
	}
}

func TestCreateApplication_MissingURL(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	body, _ := json.Marshal(map[string]string{})
	req := httptest.NewRequest("POST", "/applications", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGetApplication_NotFound(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	req := httptest.NewRequest("GET", "/applications/nonexistent", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func seedApp(t *testing.T, s *mockStore) *domain.Application {
	t.Helper()
	now := time.Now().UTC()
	a := &domain.Application{JDURL: "https://example.com", CreatedAt: now, UpdatedAt: now}
	spotted := now
	a.Phases.SpottedAt = &spotted
	_ = s.CreateApplication(a)
	return a
}

func TestDeleteApplication(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	a := seedApp(t, s)
	req := httptest.NewRequest("DELETE", "/applications/"+a.ID, nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", w.Code)
	}
}

func TestDeleteApplication_NotFound(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	req := httptest.NewRequest("DELETE", "/applications/nonexistent", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestAdvance_Valid(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	a := seedApp(t, s)
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/advance", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestAdvance_NotFound(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	req := httptest.NewRequest("POST", "/applications/nonexistent/advance", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestAdvance_Conflict(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	a := seedApp(t, s)
	for range 4 {
		req := httptest.NewRequest("POST", "/applications/"+a.ID+"/advance", nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
	}
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/advance", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

func TestAccept_Valid(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	a := seedApp(t, s)
	for range 4 {
		req := httptest.NewRequest("POST", "/applications/"+a.ID+"/advance", nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
	}
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/accept", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestAccept_WithoutOffer_Conflict(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	a := seedApp(t, s)
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/accept", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

func TestReject_Valid(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	a := seedApp(t, s)
	req1 := httptest.NewRequest("POST", "/applications/"+a.ID+"/advance", nil)
	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, req1)
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/reject", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestReject_FromSpottedOnly_Conflict(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	a := seedApp(t, s)
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/reject", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

func TestUpdateApplication_Valid(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	a := seedApp(t, s)
	body, _ := json.Marshal(map[string]string{"jd_url": "https://updated.com"})
	req := httptest.NewRequest("PUT", "/applications/"+a.ID, bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestUpdateApplication_NotFound(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	body, _ := json.Marshal(map[string]string{"jd_url": "https://updated.com"})
	req := httptest.NewRequest("PUT", "/applications/nonexistent", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

type failStore struct{}

func (f *failStore) GetMasterResume() (*domain.MasterResume, error) {
	return nil, errInternal
}
func (f *failStore) PutMasterResume(_ *domain.MasterResume) error { return errInternal }
func (f *failStore) ListApplications() ([]*domain.Application, error) {
	return nil, errInternal
}
func (f *failStore) GetApplication(_ string) (*domain.Application, error) {
	return nil, errInternal
}
func (f *failStore) CreateApplication(_ *domain.Application) error { return errInternal }
func (f *failStore) UpdateApplication(_ *domain.Application) error { return errInternal }
func (f *failStore) DeleteApplication(_ string) error              { return errInternal }

var _ store.Storer = (*failStore)(nil)

func TestGetResume_StoreError(t *testing.T) {
	mux := newTestRouter(&failStore{})
	req := httptest.NewRequest("GET", "/resume", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestPutResume_StoreError(t *testing.T) {
	mux := newTestRouter(&failStore{})
	body, _ := json.Marshal(map[string]string{})
	req := httptest.NewRequest("PUT", "/resume", bytes.NewReader(body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestListApplications_StoreError(t *testing.T) {
	mux := newTestRouter(&failStore{})
	req := httptest.NewRequest("GET", "/applications", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestGetApplication_StoreError(t *testing.T) {
	mux := newTestRouter(&failStore{})
	req := httptest.NewRequest("GET", "/applications/any", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestDeleteApplication_StoreError(t *testing.T) {
	mux := newTestRouter(&failStore{})
	req := httptest.NewRequest("DELETE", "/applications/any", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestAdvance_StoreGetError(t *testing.T) {
	mux := newTestRouter(&failStore{})
	req := httptest.NewRequest("POST", "/applications/any/advance", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestAccept_StoreGetError(t *testing.T) {
	mux := newTestRouter(&failStore{})
	req := httptest.NewRequest("POST", "/applications/any/accept", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestReject_StoreGetError(t *testing.T) {
	mux := newTestRouter(&failStore{})
	req := httptest.NewRequest("POST", "/applications/any/reject", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestUpdateApplication_BadJSON(t *testing.T) {
	s := newMockStore()
	mux := newTestRouter(s)
	a := seedApp(t, s)
	req := httptest.NewRequest("PUT", "/applications/"+a.ID, bytes.NewReader([]byte("{bad")))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestNewRouter_Smoke(t *testing.T) {
	s := newMockStore()
	mux := NewRouter(s, nil)
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 from root, got %d", w.Code)
	}
}

type updateFailStore struct {
	mockStore
}

func newUpdateFailStore(t *testing.T) *updateFailStore {
	t.Helper()
	s := &updateFailStore{mockStore: *newMockStore()}
	return s
}

func (u *updateFailStore) UpdateApplication(_ *domain.Application) error { return errInternal }

func TestAdvance_StoreUpdateError(t *testing.T) {
	s := newUpdateFailStore(t)
	mux := newTestRouter(s)
	a := seedApp(t, &s.mockStore)
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/advance", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestAccept_StoreUpdateError(t *testing.T) {
	s := newUpdateFailStore(t)
	mux := newTestRouter(s)
	a := seedApp(t, &s.mockStore)
	for range 4 {
		req := httptest.NewRequest("POST", "/applications/"+a.ID+"/advance", nil)
		w := httptest.NewRecorder()
		_ = s.mockStore.applications[a.ID].Advance()
		_ = w
		_ = req
	}
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/accept", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestReject_StoreUpdateError(t *testing.T) {
	s := newUpdateFailStore(t)
	mux := newTestRouter(s)
	a := seedApp(t, &s.mockStore)
	_ = a.Advance()
	s.applications[a.ID] = a
	req := httptest.NewRequest("POST", "/applications/"+a.ID+"/reject", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}
