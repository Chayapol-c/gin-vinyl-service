package album

import (
	"context"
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
