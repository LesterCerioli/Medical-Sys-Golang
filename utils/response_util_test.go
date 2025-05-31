package utils

import (
	"encoding/json"
	"io/ioutil"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

func TestRespondWithJSON(t *testing.T) {
	// Create a new Fiber app
	app := fiber.New()

	// Create an instance of JSONResponseUtil
	jsonResponseUtil := &JSONResponseUtil{}

	// Define a test payload
	testPayload := map[string]string{
		"message": "Hello, World!",
	}

	// Define the expected status code
	expectedStatusCode := fiber.StatusOK

	// Define the expected JSON response
	expectedResponse, err := json.Marshal(testPayload)
	require.NoError(t, err)

	// Set up a test route to use the RespondWithJSON function
	app.Get("/test", func(c *fiber.Ctx) error {
		return jsonResponseUtil.RespondWithJSON(c, expectedStatusCode, testPayload)
	})

	// Create a test request
	req := httptest.NewRequest("GET", "/test", nil)

	// Send the test request
	resp, err := app.Test(req, -1) // Capture both the response and error
	require.NoError(t, err)

	// Ensure the response body is closed after reading
	defer resp.Body.Close()

	// Check the status code
	require.Equal(t, expectedStatusCode, resp.StatusCode)

	// Read the response body
	respBody, err := ioutil.ReadAll(resp.Body)
	require.NoError(t, err)

	// Check the JSON response
	require.JSONEq(t, string(expectedResponse), string(respBody))

	// Check the Content-Type header
	require.Equal(t, "application/json", resp.Header.Get("Content-Type"))
}
