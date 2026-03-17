package recipes

import (
	"errors"
	"net/http"
	"testing"

	handlerResponses "github.com/SuperNinjaFat/Recipe-API/lib/handler"
	"github.com/SuperNinjaFat/Recipe-API/lib/handlertest"
	"github.com/gin-gonic/gin"
)

func TestDeleteRecipeHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []handlertest.TestRequestEntry{
		{
			Name:                "Success - Delete an entry",
			RequestParams:       gin.Params{{Key: "id", Value: "3"}},
			MockStoreReturnData: int64(1),
			ExpectedStatus:      http.StatusNoContent,
		},
		{
			Name:           "No ID param specified",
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
			Name:           "Internal error",
			RequestParams:  gin.Params{{Key: "id", Value: "3"}},
			MockStoreErr:   errors.New("database error"),
			ExpectedStatus: http.StatusInternalServerError,
			ExpectedBody: map[string]any{
				"error": handlerResponses.ResponseErrorInternal,
			},
		},
		{
			Name:                "No entry found",
			RequestParams:       gin.Params{{Key: "id", Value: "555"}},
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
	}, (*Handler).DeleteRecipe, http.MethodDelete, "/recipes")
}
