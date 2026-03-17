package recipes

import (
	"database/sql"
	"errors"
	"net/http"
	"testing"

	handlerResponses "github.com/SuperNinjaFat/Recipe-API/lib/handler"
	"github.com/SuperNinjaFat/Recipe-API/lib/handlertest"
	"github.com/SuperNinjaFat/Recipe-API/lib/models"
	"github.com/gin-gonic/gin"
)

func TestGetRecipeHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	//Need to set up test fields in test objects:
	//test name
	//requestParam
	//mockStoreRecipe - GetRecipe handler returns (*models.Recipe, error) so that's what we need for mock store data
	//mockStoreErr
	//expectedStatus
	//expectedBody - The reason why we want the expected body as a map of string and any because we're straight away going to check each key against the tested returned response body.
	tests := []handlertest.TestRequestEntry{
		//What actually needs to be tested for GetRecipe?
		//an expected request that actually works; valid request and expected response with a recipe returned
		//invalid id parameter submission
		//No recipe found
		//internal error returned
		{
			Name:          "Success - Submission that correctly goes through",
			RequestParams: gin.Params{{Key: "id", Value: "3"}},
			MockStoreReturnData: &models.Recipe{
				Id:          int64(3),
				Name:        "Tasty Potroast",
				Description: "This is a tastey potroast. 1) You roast a pot 2)??? 3) Profit!",
				CreatedOn:   "2025-10-08T23:43:41.092873-04:00",
			},
			MockStoreErr:   nil,
			ExpectedStatus: http.StatusOK,
			ExpectedBody: map[string]any{
				"id":          float64(3),
				"name":        "Tasty Potroast",
				"description": "This is a tastey potroast. 1) You roast a pot 2)??? 3) Profit!",
				"createdOn":   "2025-10-08T23:43:41.092873-04:00",
			},
		},
		{
			Name:                "Invalid id parameter submission",
			RequestParams:       gin.Params{{Key: "id", Value: "notanumberbutastring"}},
			MockStoreReturnData: nil,
			MockStoreErr:        nil,
			ExpectedStatus:      http.StatusBadRequest,
			ExpectedBody: map[string]any{
				"error": handlerResponses.ResponseErrorInvalidParamId,
			},
		},
		{
			Name:                "No recipe found",
			RequestParams:       gin.Params{{Key: "id", Value: "567"}},
			MockStoreReturnData: nil,
			MockStoreErr:        sql.ErrNoRows,
			ExpectedStatus:      http.StatusNotFound,
			ExpectedBody:        nil,
		},
		{
			Name:                "Internal error",
			RequestParams:       gin.Params{{Key: "id", Value: "67"}},
			MockStoreReturnData: nil,
			MockStoreErr:        errors.New("database error"),
			ExpectedStatus:      http.StatusInternalServerError,
			ExpectedBody: map[string]any{
				"error": handlerResponses.ResponseErrorInternal,
			},
		},
	}

	//Loop through them with range, using t.Run over them
	//You need to create a fresh recorder every test and gin test context
	//Set the context request to a httptest.NewRequest with bytes.NewBufferString over the request body test data
	//Set up a handler with the mock store with test data
	//Call the handler
	//Check that the status code matches the test data expected status code
	//Check the response body. You'll need to json.Unmarshal it first (w/error handling) and check each value

	handlertest.RunTests(t, tests, func(data any, err error) *Handler {
		return &Handler{
			Store: &MockStore{
				ReturnData: data,
				ReturnErr:  err,
			},
		}
	}, (*Handler).GetRecipe, http.MethodGet, "/recipes")
}
