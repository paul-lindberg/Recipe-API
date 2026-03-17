package handlertest

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type TestRequestEntry struct {
	Name                string
	RequestParams       gin.Params
	RequestBody         io.Reader
	MockStoreErr        error
	MockStoreReturnData any
	ExpectedStatus      int
	ExpectedBody        map[string]any
}

func setUpRecorderContext(method string, target string, bodyIoReader io.Reader, params gin.Params) (*httptest.ResponseRecorder, *gin.Context) {
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)

	// Create the HTTP request with JSON body
	ctx.Request = httptest.NewRequest(
		method,
		target,
		bodyIoReader,
	)
	ctx.Request.Header.Set("Content-Type", "application/json")
	if len(params) != 0 {
		ctx.Params = params
	}
	return w, ctx
}

func assertResponse(t *testing.T, w *httptest.ResponseRecorder, expectedBody map[string]any, expectedStatus int, actualStatus int) {
	//Verify status
	assert.Equal(t, expectedStatus, actualStatus)

	// Skip body verification if no expected body (e.g., 404 with no content)
	if expectedBody == nil {
		return
	}

	//Verify body
	var actualBody map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &actualBody)
	assert.NoError(t, err)

	assert.Equal(t, expectedBody, actualBody)
}

func RunTest[H any](t *testing.T, tt TestRequestEntry, newHandler func(any, error) *H, handlerFunc func(*H, *gin.Context), method string, target string) {
	t.Run(tt.Name, func(t *testing.T) {
		//Set up recorder and context with a GET /recipes request with nothing passed with the body nor parameters
		w, ctx := setUpRecorderContext(method, target, tt.RequestBody, tt.RequestParams)

		//Set up the handler
		handler := newHandler(tt.MockStoreReturnData, tt.MockStoreErr)

		//Call handler
		handlerFunc(handler, ctx)

		// assert response
		assertResponse(t, w, tt.ExpectedBody, tt.ExpectedStatus, ctx.Writer.Status())
	})
}

func RunTests[H any](t *testing.T, tests []TestRequestEntry, newHandler func(any, error) *H, handlerFunc func(*H, *gin.Context), method string, target string) {
	for _, tt := range tests {
		RunTest(t, tt, newHandler, handlerFunc, method, target)
	}
}
