package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"github.com/plarionov/gostudylinkservice/internal/database"
	"github.com/plarionov/gostudylinkservice/internal/model"
	"github.com/plarionov/gostudylinkservice/internal/repository"
	"github.com/plarionov/gostudylinkservice/internal/service"
)

func prepareLinksHandler(t *testing.T) *LinksHandler {
	db, err := sqlx.Connect("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.ApplySchema(db); err != nil {
		t.Fatal(err)
	}
	return &LinksHandler{
		linkService: service.NewLinkService(
			repository.NewRepository(db),
		),
	}
}

func TestLinksHandler_handleCreateSuccess(t *testing.T) {
	h := prepareLinksHandler(t)

	request := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"url":"https://example.com/a"}`))
	response := httptest.NewRecorder()
	h.handleCreate(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("want status OK, got %d", response.Code)
	}
	var responseBody model.CreateLinkResponse
	json.NewDecoder(response.Body).Decode(&responseBody)
	if responseBody.ShortCode == "" {
		t.Fatalf("want short code not empty, got %s", responseBody.ShortCode)
	}
}

func TestLinksHandler_handleCreateInvalidURL(t *testing.T) {
	h := prepareLinksHandler(t)

	testCases := []struct {
		name       string
		url        string
		wantStatus int
	}{
		{
			name:       "invalid JSON",
			url:        "{",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid URL",
			url:        `{"url":"invalid-url"}`,
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "Empty URL",
			url:        `{"url":""}`,
			wantStatus: http.StatusUnprocessableEntity,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(testCase.url))
			response := httptest.NewRecorder()
			h.handleCreate(response, request)
			if response.Code != testCase.wantStatus {
				t.Fatalf("want status %d, got %d", testCase.wantStatus, response.Code)
			}
		})
	}
}

func TestLinksHandler_handleGet(t *testing.T) {
	h := prepareLinksHandler(t)

	var responseBody model.CreateLinkResponse
	request := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"url":"https://example.com/a"}`))
	response := httptest.NewRecorder()
	h.handleCreate(response, request)
	json.NewDecoder(response.Body).Decode(&responseBody)

	testCases := []struct {
		name       string
		shortCode  string
		wantStatus int
	}{
		{
			name:       "existing link",
			shortCode:  responseBody.ShortCode,
			wantStatus: http.StatusOK,
		},
		{
			name:       "non-existing link",
			shortCode:  "xyz",
			wantStatus: http.StatusNotFound,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/links/{short_code}", nil)
			request.SetPathValue("short_code", testCase.shortCode)
			response := httptest.NewRecorder()
			h.handleGet(response, request)
			if response.Code != testCase.wantStatus {
				t.Fatalf("want status %d, got %d", testCase.wantStatus, response.Code)
			}
		})
	}
}

func TestLinksHandler_handleStats(t *testing.T) {

	testStats := func(h *LinksHandler, shortCode string, wantVisits int) model.GetLinkStatsResponse {
		var statsResponse model.GetLinkStatsResponse

		request := httptest.NewRequest(http.MethodGet, "/links/{short_code}/stats", nil)
		request.SetPathValue("short_code", shortCode)
		response := httptest.NewRecorder()

		h.handleStats(response, request)
		json.NewDecoder(response.Body).Decode(&statsResponse)
		if statsResponse.Visits != wantVisits {
			t.Fatalf("want visits %d, got %d", wantVisits, statsResponse.Visits)
		}
		return statsResponse
	}

	h := prepareLinksHandler(t)

	var createResponse model.CreateLinkResponse
	request := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"url":"https://example.com/a"}`))
	response := httptest.NewRecorder()
	h.handleCreate(response, request)
	json.NewDecoder(response.Body).Decode(&createResponse)

	testStats(h, createResponse.ShortCode, 0)

	for i := 1; i <= 5; i++ {
		request := httptest.NewRequest(http.MethodGet, "/links/{short_code}", nil)
		request.SetPathValue("short_code", createResponse.ShortCode)
		response := httptest.NewRecorder()
		h.handleGet(response, request)
		testStats(h, createResponse.ShortCode, i)
	}
}

func TestLinksHandler_handleList(t *testing.T) {

	testList := func(h *LinksHandler, wantLinks int) []model.Link {
		var responseBody []model.Link
		request := httptest.NewRequest(http.MethodGet, "/links", nil)
		response := httptest.NewRecorder()
		h.handleList(response, request)
		json.NewDecoder(response.Body).Decode(&responseBody)
		if len(responseBody) != wantLinks {
			t.Fatalf("want %d links, got %d", wantLinks, len(responseBody))
		}
		return responseBody
	}

	h := prepareLinksHandler(t)

	testList(h, 0)

	linksCount := 10
	for range linksCount {
		request := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"url":"https://example.com/a"}`))
		response := httptest.NewRecorder()
		h.handleCreate(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("want status OK, got %d", response.Code)
		}
	}

	testList(h, linksCount)

}

func TestLinksHandler_handleDelete(t *testing.T) {
	h := prepareLinksHandler(t)

	var createResponse model.CreateLinkResponse
	request := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"url":"https://example.com/a"}`))
	response := httptest.NewRecorder()
	h.handleCreate(response, request)
	json.NewDecoder(response.Body).Decode(&createResponse)
	if createResponse.ShortCode == "" {
		t.Fatalf("want short code not empty, got %s", createResponse.ShortCode)
	}

	request = httptest.NewRequest(http.MethodDelete, "/links/{short_code}", nil)
	request.SetPathValue("short_code", createResponse.ShortCode)
	response = httptest.NewRecorder()
	h.handleDelete(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("want status NoContent, got %d", response.Code)
	}
}
