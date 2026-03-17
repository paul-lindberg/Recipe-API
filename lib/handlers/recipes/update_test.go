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

func TestUpdateRecipeHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []handlertest.TestRequestEntry{
		{
			Name:                "Success - Updates a recipe",
			RequestParams:       gin.Params{{Key: "id", Value: "3"}},
			RequestBody:         bytes.NewBufferString(`{"name": "Pasta", "description": "Delicious Italian pasta"}`),
			MockStoreReturnData: int64(1),
			ExpectedStatus:      http.StatusNoContent,
		},
		{
			Name:           "No id specified",
			ExpectedStatus: http.StatusBadRequest,
			ExpectedBody: map[string]any{
				"error": handlerResponses.ResponseErrorNoParamId,
			},
		},
		{
			Name:           "Invalid id parameter submission",
			RequestParams:  gin.Params{{Key: "id", Value: "notanumberbutastring"}},
			MockStoreErr:   nil,
			ExpectedStatus: http.StatusBadRequest,
			ExpectedBody: map[string]any{
				"error": handlerResponses.ResponseErrorInvalidParamId,
			},
		},
		{
			Name:           handlerResponses.ResponseErrorInvalidJSON,
			RequestParams:  gin.Params{{Key: "id", Value: "3"}},
			RequestBody:    bytes.NewBufferString(`{not valid json}`),
			ExpectedStatus: http.StatusBadRequest,
			ExpectedBody:   map[string]any{"error": handlerResponses.ResponseErrorInvalidJSON},
		},
		{
			Name:           "Internal error",
			RequestParams:  gin.Params{{Key: "id", Value: "3"}},
			RequestBody:    bytes.NewBufferString(`{"name": "Pasta", "description": "Delicious Italian pasta"}`),
			MockStoreErr:   errors.New("database error"),
			ExpectedStatus: http.StatusInternalServerError,
			ExpectedBody: map[string]any{
				"error": handlerResponses.ResponseErrorInternal,
			},
		},
		{
			Name:                "No entry found",
			RequestParams:       gin.Params{{Key: "id", Value: "555"}},
			RequestBody:         bytes.NewBufferString(`{"name": "Pasta", "description": "Delicious Italian pasta"}`),
			MockStoreReturnData: int64(0),
			ExpectedStatus:      http.StatusNotFound,
		},
	}

	handlertest.RunTests(t, tests, func(data any, err error) *Handler {
		return &Handler{
			Store: &MockStore{
				ReturnData: data,
				ReturnErr:  err,
			},
		}
	}, (*Handler).UpdateRecipe, http.MethodPatch, "/recipes")
}
