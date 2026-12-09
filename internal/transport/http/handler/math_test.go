package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestMathHandler(t *testing.T) {
	testCase := []struct {
		name            string
		path            string
		expectedStatus  int
		expectedResults []int
		expectedError   string
	}{
		{
			name:            "valid fibonacci number",
			path:            "/fibonacci/5",
			expectedStatus:  http.StatusOK,
			expectedResults: []int{0, 1, 1, 2, 3},
		},
		{
			name:            "minimum fibonacci number",
			path:            "/fibonacci/1",
			expectedStatus:  http.StatusOK,
			expectedResults: []int{0},
		},
		{
			name:           "invalid number",
			path:           "/fibonacci/ten",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid number",
		},
		{
			name:           "invalid number",
			path:           "/fibonacci/10000001",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Number is too large",
		},
	}

	router := newTestRouter(t)
	for _, tt := range testCase {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			if tt.expectedError != "" {
				var response struct {
					Error string `json:"error"`
				}

				if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
					t.Errorf("Failed to decode response body: %v", err)
				}

				if response.Error != tt.expectedError {
					t.Errorf("Expected error %s, got %s", tt.expectedError, response.Error)
				}
				return
			}

			var response struct {
				Result []int `json:"result"`
			}

			if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
				t.Errorf("Failed to decode response body: %v", err)
			}

			if !reflect.DeepEqual(response.Result, tt.expectedResults) {
				t.Errorf("Expected results %v, got %v", tt.expectedResults, response.Result)
			}
		})
	}
}
