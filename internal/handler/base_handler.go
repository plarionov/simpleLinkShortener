package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strconv"
	"time"

	"github.com/plarionov/gostudylinkservice/internal/apperrors"
)

type statusResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func newstatusResponseWriter(w http.ResponseWriter) *statusResponseWriter {
	return &statusResponseWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

func (mw *statusResponseWriter) WriteHeader(statusCode int) {
	mw.ResponseWriter.WriteHeader(statusCode)
	mw.statusCode = statusCode
}

func logResponseMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log := slog.With("method", r.Method, "path", r.URL.Path)
		log.Info("request")

		sw := newstatusResponseWriter(w)

		defer func() {
			if err := recover(); err != nil {
				slog.Error("panic recovered", "error", err, "stack", string(debug.Stack()))
				sw.statusCode = http.StatusInternalServerError
				writeResponseError(sw, apperrors.ErrInternal)
			}
			log.Info("request completed", "status", sw.statusCode)
		}()

		next.ServeHTTP(sw, r)
	})
}

func requestTimeoutMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func AddMiddleware(mux *http.ServeMux) http.Handler {
	return logResponseMiddleware(requestTimeoutMiddleware(mux))
}

func RegisterDefaultRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", defaultRouteHandler)
}

func defaultRouteHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hello, World!"))
}

func encodeJSONResponse(w http.ResponseWriter, data any) error {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		writeResponseError(w, apperrors.ErrEncodingFailed)
		return err
	}
	return nil
}

func parsePaginationParams(r *http.Request) (int, int) {
	var (
		limit  int
		offset int
	)
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			offset = n
		}
	}
	return limit, offset
}

func writeResponseError(w http.ResponseWriter, err error) {
	switch {
	case err == nil:
		return
	case errors.Is(err, apperrors.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, apperrors.ErrAlreadyExists):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, apperrors.ErrCreationFailed):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, apperrors.ErrDecodingFailed):
		slog.Error("failed to decode request", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, apperrors.ErrEncodingFailed):
		slog.Error("failed to encode response", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	case errors.Is(err, apperrors.ErrInternal):
		http.Error(w, err.Error(), http.StatusInternalServerError)
	case errors.Is(err, apperrors.ErrRequestTimeout):
		http.Error(w, err.Error(), http.StatusGatewayTimeout)
	case errors.Is(err, apperrors.ErrRequestCanceled):
		http.Error(w, err.Error(), http.StatusRequestTimeout)
	case errors.Is(err, apperrors.ErrInvalidURL):
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
	default:
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
