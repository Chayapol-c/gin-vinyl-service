package album

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

type MockAlbumRepo struct {
	mock.Mock
}

func (m *MockAlbumRepo) GetAll(ctx context.Context, offset, limit int, sortBy, order string) ([]AlbumStorage, int64, error) {
	args := m.Called(ctx, offset, limit, sortBy, order)
	return args.Get(0).([]AlbumStorage), args.Get(1).(int64), args.Error(2)
}

func (m *MockAlbumRepo) GetByID(ctx context.Context, id string) (*AlbumStorage, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*AlbumStorage), args.Error(1)
}

func (m *MockAlbumRepo) Create(ctx context.Context, album *AlbumStorage) error {
	args := m.Called(ctx, album)
	return args.Error(0)
}

func (m *MockAlbumRepo) UpdateByID(ctx context.Context, id string, album *AlbumStorage) error {
	args := m.Called(ctx, id, album)
	return args.Error(0)
}

func (m *MockAlbumRepo) DeleteByID(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func setupTextContext(method, path string) (*httptest.ResponseRecorder, *gin.Context) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, path, nil)
	if id := path[strings.LastIndex(path, "/")+1:]; id != "" {
		c.Params = gin.Params{{Key: "id", Value: id}}
	}
	return w, c
}

func TestGetAlbumById(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		mockAlbum := &AlbumStorage{
			ID:     "1",
			Title:  "title",
			Artist: "artist",
			Price:  10.00,
		}
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("GetByID", mock.Anything, "123").Return(mockAlbum, nil)

		w, c := setupTextContext(http.MethodGet, "/albums/123")
		handler := NewHandler(mockRepo)

		handler.GetAlbumByID(c)

		if w.Result().StatusCode != 200 {
			t.Errorf("expect http status 200 but actual %d\n", w.Result().StatusCode)
		}

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "title")
	})

	t.Run("not found", func(t *testing.T) {
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("GetByID", mock.Anything, "123").Return(&AlbumStorage{}, gorm.ErrRecordNotFound)

		w, c := setupTextContext(http.MethodGet, "/albums/123")
		handler := NewHandler(mockRepo)

		handler.GetAlbumByID(c)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("internal error", func(t *testing.T) {
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("GetByID", mock.Anything, "123").Return(&AlbumStorage{}, errors.New("error"))

		w, c := setupTextContext(http.MethodGet, "/albums/123")
		handler := NewHandler(mockRepo)

		handler.GetAlbumByID(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

}

func TestPostAlbums(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(a *AlbumStorage) bool {
			return a.ID == "1" && a.Title == "title" && a.Artist == "artist" && a.Price == 10.00
		})).Return(nil)

		body, _ := json.Marshal(AlbumStorage{
			ID: "1", Title: "title", Artist: "artist", Price: 10.00,
		})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/albums", bytes.NewReader(body))

		handler := NewHandler(mockRepo)
		handler.PostAlbums(c)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), `"title":"title"`)
		assert.Contains(t, w.Body.String(), `"artist":"artist"`)
		assert.Contains(t, w.Body.String(), `"price":10`)
	})

	t.Run("bad request - empty body", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/albums", strings.NewReader("{}"))

		handler := NewHandler(new(MockAlbumRepo))
		handler.PostAlbums(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "BAD_REQUEST")
	})

	t.Run("bad request - invalid json", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/albums", strings.NewReader("not json"))

		handler := NewHandler(new(MockAlbumRepo))
		handler.PostAlbums(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("internal error", func(t *testing.T) {
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("Create", mock.Anything, mock.Anything).Return(errors.New("db error"))

		body, _ := json.Marshal(AlbumStorage{ID: "1", Title: "t", Artist: "a", Price: 1.0})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/albums", bytes.NewReader(body))

		handler := NewHandler(mockRepo)
		handler.PostAlbums(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		mockRepo.AssertExpectations(t)
	})
}

func TestUpdateAlbums(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		mockAlbum := &AlbumStorage{
			ID:     "1",
			Title:  "update title",
			Artist: "artist",
			Price:  10.00,
		}
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("UpdateByID", mock.Anything, "1", mock.AnythingOfType("*album.AlbumStorage")).Return(nil)

		body, _ := json.Marshal(mockAlbum)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/albums/1", bytes.NewReader(body))
		c.Params = gin.Params{{Key: "id", Value: "1"}}

		handler := NewHandler(mockRepo)
		handler.UpdateAlbum(c)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("not found", func(t *testing.T) {
		mockAlbum := &AlbumStorage{
			ID:     "1",
			Title:  "update title",
			Artist: "artist",
			Price:  10.00,
		}
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("UpdateByID", mock.Anything, "1", mock.AnythingOfType("*album.AlbumStorage")).Return(gorm.ErrRecordNotFound)

		body, _ := json.Marshal(mockAlbum)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/albums/1", bytes.NewReader(body))
		c.Params = gin.Params{{Key: "id", Value: "1"}}

		handler := NewHandler(mockRepo)
		handler.UpdateAlbum(c)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("bad request - empty body", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/albums/1", strings.NewReader("{}"))

		handler := NewHandler(new(MockAlbumRepo))
		handler.PostAlbums(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "BAD_REQUEST")
	})

	t.Run("bad request - invalid json", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/albums/1", strings.NewReader("not json"))
		c.Params = gin.Params{{Key: "id", Value: "1"}}

		handler := NewHandler(new(MockAlbumRepo))
		handler.UpdateAlbum(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestDeleteAlbumById(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("DeleteByID", mock.Anything, "1").Return(nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodDelete, "/albums/1", nil)
		c.Params = gin.Params{{Key: "id", Value: "1"}}

		handler := NewHandler(mockRepo)
		handler.DeleteAlbum(c)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusNoContent, w.Code)
	})
}
