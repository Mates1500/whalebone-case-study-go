package user

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type fakeRepo struct {
	users map[uuid.UUID]*User
}

func (fake *fakeRepo) Create(_ context.Context, usr *User) error {
	fake.users[usr.ExternalID] = usr
	return nil
}

func (fake *fakeRepo) GetByExternalID(_ context.Context, id uuid.UUID) (*User, error) {
	usr, ok := fake.users[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return usr, nil
}

func newTestRouter() (*gin.Engine, *fakeRepo) {
	gin.SetMode(gin.TestMode)
	repo := &fakeRepo{users: map[uuid.UUID]*User{}}
	controller := NewController(repo)
	router := gin.New()
	controller.RegisterRoutes(router)
	return router, repo
}

func TestSavePersistsSuppliedID(t *testing.T) {
	router, repo := newTestRouter()
	id := uuid.New()
	dateOfBirth := time.Date(1815, 12, 10, 0, 0, 0, 0, time.UTC)
	request := SaveRequest{ExternalID: id, Name: "Ada", Email: "ada@example.com", DateOfBirth: &dateOfBirth}

	body, _ := json.Marshal(request)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/save", bytes.NewReader(body)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body: %s)", recorder.Code, recorder.Body.String())
	}
	if _, ok := repo.users[id]; !ok {
		t.Error("user not stored under the supplied external_id")
	}
}

func TestSaveRejectsMissingID(t *testing.T) {
	router, _ := newTestRouter()
	dateOfBirth := time.Date(1815, 12, 10, 0, 0, 0, 0, time.UTC)
	request := SaveRequest{Name: "Ada", Email: "ada@example.com", DateOfBirth: &dateOfBirth}

	body, _ := json.Marshal(request)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/save", bytes.NewReader(body)))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
}

func TestGet(t *testing.T) {
	router, repo := newTestRouter()
	id := uuid.New()
	repo.users[id] = &User{ExternalID: id, Name: "Ada", Email: "ada@example.com"}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/"+id.String(), nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("found: status = %d, want 200", recorder.Code)
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/"+uuid.New().String(), nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("unknown: status = %d, want 404", recorder.Code)
	}
}
