package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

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

func TestCafeCount(t *testing.T) {
	const city = "moscow"
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(len(cafeList[city]), 100)},
	}

	for _, v := range requests {
		t.Run(fmt.Sprintf("count=%d", v.count), func(t *testing.T) {
			response := httptest.NewRecorder()
			path := fmt.Sprintf("/cafe?city=%s&count=%d", city, v.count)
			req := httptest.NewRequest(http.MethodGet, path, nil)
			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code)

			body := strings.TrimSpace(response.Body.String())
			got := 0
			if body != "" {
				got = len(strings.Split(body, ","))
			}
			assert.Equal(t, v.want, got)
		})
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
		{search: "КоФе", wantCount: 2},
		{search: "ВИЛКА", wantCount: 1},
	}

	for _, v := range requests {
		t.Run("search="+v.search, func(t *testing.T) {
			response := httptest.NewRecorder()
			path := "/cafe?city=moscow&search=" + url.QueryEscape(v.search)
			req := httptest.NewRequest(http.MethodGet, path, nil)
			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code)

			var cafes []string
			if body := strings.TrimSpace(response.Body.String()); body != "" {
				cafes = strings.Split(body, ",")
			}
			assert.Len(t, cafes, v.wantCount)

			search := strings.ToLower(v.search)
			for _, cafe := range cafes {
				assert.True(t, strings.Contains(strings.ToLower(cafe), search),
					"название %q должно содержать %q без учёта регистра", cafe, v.search)
			}
		})
	}
}
