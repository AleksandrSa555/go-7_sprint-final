package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestNegativScript(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	reqNegative := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}

	for _, v := range reqNegative {
		response := httptest.NewRecorder()
		request := httptest.NewRequest("GET", v.request, nil)

		handler.ServeHTTP(response, request)
		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList["moscow"])},
	}

	for _, v := range requests {
		url := fmt.Sprintf("/cafe?city=moscow&count=%d", v.count)
		response := httptest.NewRecorder()
		request := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, request)

		require.Equal(t, http.StatusOK, response.Code)
		body := strings.TrimSpace(response.Body.String())

		var res int
		if body == "" {
			res = 0
		} else {
			res = len(strings.Split(body, ","))
		}
		assert.Equal(t, v.want, res, "count=%d", v.count)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{"search=фасоль", 0},
		{"search=кофе", 2},
		{"search=вилка", 1},
	}

	for _, v := range requests {
		url := fmt.Sprintf("/cafe?city=moscow&%s", v.search)
		response := httptest.NewRecorder()
		request := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, request)

		require.Equal(t, http.StatusOK, response.Code)
		body := strings.TrimSpace(response.Body.String())

		var cafes []string
		if body != "" {
			cafes = strings.Split(body, ",")
		}
		assert.Equal(t, v.wantCount, len(cafes), "search=%s", v.search)

		searchWord := strings.TrimPrefix(v.search, "search=")

		for _, cafe := range cafes {
			assert.True(t, strings.Contains(strings.ToLower(cafe), strings.ToLower(searchWord)),
				"кафе %q не содержит %q", cafe, searchWord)
		}
	}
}
