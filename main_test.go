package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// These tests cover the frontend routes and request validation.
// None of them reach Redis, so they run without a Redis server.

func doRequest(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestIndexPageIsServed(t *testing.T) {
	w := doRequest(setupRouter(), http.MethodGet, "/", "")

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "text/html")
	assert.Contains(t, w.Body.String(), `<form id="shorten-form"`)
}

func TestStaticAssetsAreServed(t *testing.T) {
	r := setupRouter()
	for _, path := range []string{"/static/app.js", "/static/style.css"} {
		w := doRequest(r, http.MethodGet, path, "")
		assert.Equal(t, http.StatusOK, w.Code, path)
		assert.NotEmpty(t, w.Body.String(), path)
	}
}

func TestApiWelcome(t *testing.T) {
	w := doRequest(setupRouter(), http.MethodGet, "/api", "")

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Welcome to the URL Shortener API")
}

func TestCreateShortUrlRejectsInvalidInput(t *testing.T) {
	r := setupRouter()
	cases := map[string]string{
		"missing user_id":     `{"long_url":"https://example.com"}`,
		"not a url":           `{"long_url":"hello world","user_id":"u1"}`,
		"javascript scheme":   `{"long_url":"javascript:alert(1)","user_id":"u1"}`,
		"ftp scheme":          `{"long_url":"ftp://example.com/file","user_id":"u1"}`,
		"scheme without host": `{"long_url":"https://","user_id":"u1"}`,
	}
	for name, body := range cases {
		w := doRequest(r, http.MethodPost, "/create-short-url", body)
		assert.Equal(t, http.StatusBadRequest, w.Code, name)
	}
}
