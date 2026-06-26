package handler

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/plarionov/gostudylinkservice/internal/apperrors"
	"github.com/plarionov/gostudylinkservice/internal/model"
	"github.com/plarionov/gostudylinkservice/internal/repository"
	"github.com/plarionov/gostudylinkservice/internal/service"
)

func RegisterLinksRoutes(mux *http.ServeMux, repository *repository.Repository) {
	linksHandler := LinksHandler{linkService: service.NewLinkService(repository)}

	mux.HandleFunc("POST /links", linksHandler.handleCreate)
	mux.HandleFunc("GET /links/{short_code}/stats", linksHandler.handleStats)
	mux.HandleFunc("GET /links/{short_code}", linksHandler.handleGet)
	mux.HandleFunc("DELETE /links/{short_code}", linksHandler.handleDelete)
	mux.HandleFunc("GET /links", linksHandler.handleList)
}

type LinksHandler struct {
	linkService *service.LinkService
}

func (h *LinksHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	requestData := &model.CreateLinkRequest{}
	err := json.NewDecoder(r.Body).Decode(requestData)
	if err != nil {
		writeResponseError(w, apperrors.ErrDecodingFailed)
		return
	}

	linkURL, err := url.ParseRequestURI(requestData.OriginalURL)
	if err != nil {
		writeResponseError(w, apperrors.ErrInvalidURL)
		return
	}

	link, err := h.linkService.CreateLink(ctx, linkURL.String())
	if err != nil {
		writeResponseError(w, err)
		return
	}

	encodeJSONResponse(w, &model.CreateLinkResponse{ShortCode: link.ShortCode})
}

func (h *LinksHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	shortCode := r.PathValue("short_code")
	link, err := h.linkService.GetLink(ctx, shortCode)
	if err != nil {
		writeResponseError(w, err)
		return
	}

	encodeJSONResponse(w, &model.GetLinkResponse{URL: link.OriginalURL, Visits: link.Visits})
}

func (h *LinksHandler) handleList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	limit, offset := parsePaginationParams(r)
	links, err := h.linkService.ListLinks(ctx, limit, offset)
	if err != nil {
		writeResponseError(w, err)
		return
	}

	encodeJSONResponse(w, &links)
}

func (h *LinksHandler) handleStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	shortCode := r.PathValue("short_code")
	link, err := h.linkService.GetLinkStats(ctx, shortCode)
	if err != nil {
		writeResponseError(w, err)
		return
	}

	encodeJSONResponse(w, &model.GetLinkStatsResponse{
		ShortCode:   link.ShortCode,
		OriginalURL: link.OriginalURL,
		CreatedAt:   link.CreatedAt,
		Visits:      link.Visits,
	})
}

func (h *LinksHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	shortCode := r.PathValue("short_code")
	err := h.linkService.DeleteLink(ctx, shortCode)
	if err != nil {
		writeResponseError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
