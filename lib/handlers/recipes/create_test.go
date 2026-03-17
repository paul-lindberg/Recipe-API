package recipes

import (
	"bytes"
	"errors"
	"net/http"
	"testing"

	handlerResponses "github.com/SuperNinjaFat/Recipe-API/lib/handler"
	"github.com/SuperNinjaFat/Recipe-API/lib/handlertest"
	"github.com/gin-gonic/gin"
)

func TestCreateRecipeHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []handlertest.TestRequestEntry{
		{
			Name:                "Success - creates recipe and returns ID",
			RequestBody:         bytes.NewBufferString(`{"name": "Pasta", "description": "Delicious Italian pasta"}`),
			MockStoreReturnData: int64(42),
			MockStoreErr:        nil,
			ExpectedStatus:      http.StatusCreated,
			ExpectedBody:        map[string]any{"id": float64(42)}, // JSON numbers decode as float64
		},
		{
			Name:                handlerResponses.ResponseErrorInvalidJSON,
			RequestBody:         bytes.NewBufferString(`{not valid json}`),
			MockStoreErr:        nil,
			ExpectedStatus:      http.StatusBadRequest,
			ExpectedBody:        map[string]any{"error": handlerResponses.ResponseErrorInvalidJSON},
			MockStoreReturnData: 0,
		},
		{
			Name:                "Missing name - validation fails",
			RequestBody:         bytes.NewBufferString(`{"name": "", "description": "Some description"}`),
			MockStoreReturnData: 0,
			MockStoreErr:        nil,
			ExpectedStatus:      http.StatusBadRequest,
			ExpectedBody:        map[string]any{"error": "Name is required and needs to not be empty"},
		},
		{
			Name:                "Missing description - validation fails",
			RequestBody:         bytes.NewBufferString(`{"name": "Pasta", "description": ""}`),
			MockStoreReturnData: 0,
			MockStoreErr:        nil,
			ExpectedStatus:      http.StatusBadRequest,
			ExpectedBody:        map[string]any{"error": "Description is required and needs to not be empty"},
		},
		{
			Name:                "Store error - returns 500",
			RequestBody:         bytes.NewBufferString(`{"name": "Pasta", "description": "Delicious pasta"}`),
			MockStoreReturnData: 0,
			MockStoreErr:        errors.New("database connection failed"),
			ExpectedStatus:      http.StatusInternalServerError,
			ExpectedBody:        map[string]any{"error": handlerResponses.ResponseErrorInternal},
		},
	}

	handlertest.RunTests(t, tests, func(data any, err error) *Handler {
		return &Handler{
			Store: &MockStore{
				ReturnData: data,
				ReturnErr:  err,
			},
		}
	}, (*Handler).CreateRecipe, http.MethodPost, "/recipes")
}
