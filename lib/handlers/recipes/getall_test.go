package recipes

import (
	"errors"
	"net/http"
	"testing"

	handlerResponses "github.com/SuperNinjaFat/Recipe-API/lib/handler"
	"github.com/SuperNinjaFat/Recipe-API/lib/handlertest"
	"github.com/SuperNinjaFat/Recipe-API/lib/models"
	"github.com/gin-gonic/gin"
)

func TestGetAllRecipesHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	//We need to test:
	//Successful submission; ie, passing nothing with a GET request and returning an array
	//Internal error response (ie; Query error)
	tests := []handlertest.TestRequestEntry{
		{
			Name: "Success - Return a list of recipes",
			MockStoreReturnData: []models.Recipe{
				{
					Id:          int64(1),
					Name:        "Spaghetti",
					Description: "Classic Italian pasta dish",
					CreatedOn:   "2025-10-01T12:00:00-04:00",
				},
				{
					Id:          int64(2),
					Name:        "Tacos",
					Description: "Mexican street tacos",
					CreatedOn:   "2025-10-02T14:30:00-04:00",
				},
			},
			MockStoreErr:   nil,
			ExpectedStatus: http.StatusOK,
			ExpectedBody: map[string]any{
				"recipes": []any{
					map[string]any{
						"id":          float64(1),
						"name":        "Spaghetti",
						"description": "Classic Italian pasta dish",
						"createdOn":   "2025-10-01T12:00:00-04:00",
					},
					map[string]any{
						"id":          float64(2),
						"name":        "Tacos",
						"description": "Mexican street tacos",
						"createdOn":   "2025-10-02T14:30:00-04:00",
					},
				},
			},
		},
		{
			Name:                "Success - Return empty list when no recipes exist",
			MockStoreReturnData: []models.Recipe{},
			MockStoreErr:        nil,
			ExpectedStatus:      http.StatusOK,
			ExpectedBody: map[string]any{
				"recipes": []any{},
			},
		},
		{
			Name:                "Internal error - Database failure",
			MockStoreReturnData: nil,
			MockStoreErr:        errors.New("database connection failed"),
			ExpectedStatus:      http.StatusInternalServerError,
			ExpectedBody: map[string]any{
				"error": handlerResponses.ResponseErrorInternal,
			},
		},
	}

	handlertest.RunTests(t, tests, func(data any, err error) *Handler {
		return &Handler{
			Store: &MockStore{
				ReturnData: data,
				ReturnErr:  err,
			},
		}
	}, (*Handler).GetAllRecipes, http.MethodGet, "/recipes")
}
