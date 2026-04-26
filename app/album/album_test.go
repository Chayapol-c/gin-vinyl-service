package album

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"gin-vinyl-service/middleware"
	"io"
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

func (m *MockAlbumRepo) GetAll(ctx context.Context, offset, limit int, sortBy, order, title string, minPrice, maxPrice float64) ([]AlbumStorage, int64, error) {
	args := m.Called(ctx, offset, limit, sortBy, order, title, minPrice, maxPrice)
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

func setupTestEngine() (*httptest.ResponseRecorder, *gin.Engine) {
	w := httptest.NewRecorder()
	engine := gin.New()
	engine.Use(middleware.ErrorHandler())
	return w, engine
}

func doAlbumRequest(method, path string, body io.Reader, repo AlbumRepository) *httptest.ResponseRecorder {
	w, engine := setupTestEngine()
	service := NewService(repo)
	handler := NewHandler(service)
	albums := engine.Group("/albums")
	{
		albums.GET("", handler.GetAlbums)
		albums.GET("/:id", handler.GetAlbumByID)
		albums.POST("", handler.PostAlbums)
		albums.PUT("/:id", handler.UpdateAlbum)
		albums.DELETE("/:id", handler.DeleteAlbum)
	}
	engine.ServeHTTP(w, httptest.NewRequest(method, path, body))
	return w
}

func TestGetAlbums(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("filter by price", func(t *testing.T) {
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("GetAll", mock.Anything, 0, 20, "title", "desc", "", 10.0, 50.0).Return([]AlbumStorage{}, int64(0), nil)

		w := doAlbumRequest(http.MethodGet, "/albums?min_price=10&max_price=50", nil, mockRepo)

		assert.Equal(t, http.StatusOK, w.Code)
		mockRepo.AssertExpectations(t)
	})

}

func TestGetAlbumById(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		mockAlbum := &AlbumStorage{
			ID:    "1",
			Title: "title",
			Artist: ArtistStorage{
				ID:   "11",
				Name: "artist 1",
			},
			Price: 10.00,
		}
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("GetByID", mock.Anything, "123").Return(mockAlbum, nil)

		w := doAlbumRequest(http.MethodGet, "/albums/123", nil, mockRepo)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "title")
	})

	t.Run("not found", func(t *testing.T) {
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("GetByID", mock.Anything, "123").Return(&AlbumStorage{}, gorm.ErrRecordNotFound)

		w := doAlbumRequest(http.MethodGet, "/albums/123", nil, mockRepo)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("internal error", func(t *testing.T) {
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("GetByID", mock.Anything, "123").Return(&AlbumStorage{}, errors.New("error"))

		w := doAlbumRequest(http.MethodGet, "/albums/123", nil, mockRepo)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

}

func TestPostAlbums(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(a *AlbumStorage) bool {
			return a.ID == "1" && a.Title == "title" && a.ArtistID == "11" && a.Price == 10.00
		})).Return(nil)

		body, _ := json.Marshal(AlbumStorage{
			ID: "1", Title: "title", ArtistID: "11", Artist: ArtistStorage{
				ID:   "11",
				Name: "artist",
			}, Price: 10.00,
		})
		w := doAlbumRequest(http.MethodPost, "/albums", bytes.NewReader(body), mockRepo)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), `"title":"title"`)
		assert.Contains(t, w.Body.String(), `"artist_id":"11"`)
		assert.Contains(t, w.Body.String(), `"price":10`)
	})

	t.Run("sanitize input - trim and escape HTML", func(t *testing.T) {
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(a *AlbumStorage) bool {
			return a.Title == "Clean Title" &&
				a.ArtistID == "1"

		})).Return(nil)

		body, _ := json.Marshal(AlbumStorage{
			ID:       "1",
			Title:    "   Clean Title  ",
			ArtistID: "1",
			Artist: ArtistStorage{
				ID:   "1",
				Name: "<script> alert(1)</script>",
			},
			Price: 10.00,
		})

		w := doAlbumRequest(http.MethodPost, "/albums", bytes.NewReader(body), mockRepo)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusCreated, w.Code)
	})

	t.Run("bad request - empty body", func(t *testing.T) {
		w := doAlbumRequest(http.MethodPost, "/albums", strings.NewReader("{}"), new(MockAlbumRepo))

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "BAD_REQUEST")
	})

	t.Run("bad request - invalid json", func(t *testing.T) {
		w := doAlbumRequest(http.MethodPost, "/albums", strings.NewReader("not json"), new(MockAlbumRepo))

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("internal error", func(t *testing.T) {
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("Create", mock.Anything, mock.Anything).Return(errors.New("db error"))

		body, _ := json.Marshal(AlbumStorage{ID: "1", Title: "t", ArtistID: "11", Artist: ArtistStorage{
			ID:   "11",
			Name: "artist",
		}, Price: 1.0})
		w := doAlbumRequest(http.MethodPost, "/albums", bytes.NewReader(body), mockRepo)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		mockRepo.AssertExpectations(t)
	})
}

func TestUpdateAlbums(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		mockAlbum := &AlbumStorage{
			ID:       "1",
			Title:    "update title",
			ArtistID: "11",
			Artist: ArtistStorage{
				ID:   "11",
				Name: "artist",
			},
			Price: 10.00,
		}
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("UpdateByID", mock.Anything, "1", mock.AnythingOfType("*album.AlbumStorage")).Return(nil)

		body, _ := json.Marshal(mockAlbum)

		w := doAlbumRequest(http.MethodPut, "/albums/1", bytes.NewReader(body), mockRepo)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("sanitize input - trim and escape HTML", func(t *testing.T) {
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("UpdateByID", mock.Anything, "1", mock.MatchedBy(func(a *AlbumStorage) bool {
			return a.Title == "Clean Title" &&
				a.ArtistID == "11"
		})).Return(nil)

		body, _ := json.Marshal(AlbumStorage{
			ID:       "1",
			Title:    "   Clean Title  ",
			ArtistID: "11",
			Artist: ArtistStorage{
				ID:   "11",
				Name: "&lt;script&gt; alert(1)&lt;/script&gt;",
			},
			Price: 10.00,
		})

		w := doAlbumRequest(http.MethodPut, "/albums/1", bytes.NewReader(body), mockRepo)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("not found", func(t *testing.T) {
		mockAlbum := &AlbumStorage{
			ID:       "1",
			Title:    "update title",
			ArtistID: "11",
			Artist: ArtistStorage{
				ID:   "11",
				Name: "artist",
			},
			Price: 10.00,
		}
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("UpdateByID", mock.Anything, "1", mock.AnythingOfType("*album.AlbumStorage")).Return(gorm.ErrRecordNotFound)

		body, _ := json.Marshal(mockAlbum)

		w := doAlbumRequest(http.MethodPut, "/albums/1", bytes.NewReader(body), mockRepo)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("bad request - empty body", func(t *testing.T) {
		w := doAlbumRequest(http.MethodPut, "/albums/1", strings.NewReader("{}"), new(MockAlbumRepo))

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "BAD_REQUEST")
	})

	t.Run("bad request - invalid json", func(t *testing.T) {
		w := doAlbumRequest(http.MethodPut, "/albums/1", strings.NewReader("not json"), new(MockAlbumRepo))

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestDeleteAlbumById(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		mockRepo := new(MockAlbumRepo)
		mockRepo.On("DeleteByID", mock.Anything, "1").Return(nil)

		w := doAlbumRequest(http.MethodDelete, "/albums/1", nil, mockRepo)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusNoContent, w.Code)
	})
}
