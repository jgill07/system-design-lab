// Package httpapi is the HTTP API of the shortener.
package httpapi

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"example.com/shortener/internal/link"
)

const (
	// maxBodyBytes is the largest request body we read. The longest URL
	// (2,048 characters of up to 4 bytes each) fits with room to spare.
	// Without a limit, one client could send gigabytes and fill the memory.
	maxBodyBytes = 16 << 10 // 16 KiB

	healthTimeout = time.Second
)

// Pinger reports whether a dependency answers.
type Pinger interface {
	Ping(ctx context.Context) error
}

type handler struct {
	links   *link.Service
	db      Pinger
	baseURL string
	logger  *slog.Logger
}

// New returns the HTTP handler of the API. baseURL is the public address of
// the service, without a slash at the end. It is used to build short URLs.
func New(links *link.Service, db Pinger, baseURL string, logger *slog.Logger) http.Handler {
	h := &handler{links: links, db: db, baseURL: baseURL, logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /links", h.createLink)
	mux.HandleFunc("GET /healthz", h.health)
	// "/healthz" also fits "/{code}". The mux picks the most specific
	// pattern, so the order of these lines does not matter.
	mux.HandleFunc("GET /{code}", h.redirect)

	return logRequests(logger, mux)
}

type createLinkRequest struct {
	URL string `json:"url"`
}

type linkResponse struct {
	Code     string `json:"code"`
	ShortURL string `json:"short_url"`
	URL      string `json:"url"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type healthResponse struct {
	Status string `json:"status"`
}

func (h *handler) createLink(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	var req createLinkRequest
	// A wrong field name ("URL", "link") is an error, not an empty url:
	// the client learns about the mistake at once.
	if err := json.UnmarshalRead(r.Body, &req, json.RejectUnknownMembers(true)); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			h.writeError(w, http.StatusRequestEntityTooLarge, "request body is too large")
			return
		}
		h.writeError(w, http.StatusBadRequest, `body must be a JSON object like {"url": "https://example.com"}`)
		return
	}

	l, err := h.links.Create(r.Context(), req.URL)
	if errors.Is(err, link.ErrInvalidURL) {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		// The client gets no details: an internal error can contain table
		// names or addresses. The details go to the log.
		h.logger.ErrorContext(r.Context(), "create link failed", "error", err)
		h.writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	shortURL := h.baseURL + "/" + l.Code
	w.Header().Set("Location", shortURL)
	h.writeJSON(w, http.StatusCreated, linkResponse{Code: l.Code, ShortURL: shortURL, URL: l.URL})
}

func (h *handler) redirect(w http.ResponseWriter, r *http.Request) {
	url, err := h.links.Resolve(r.Context(), r.PathValue("code"))
	if errors.Is(err, link.ErrNotFound) {
		h.writeError(w, http.StatusNotFound, "link not found")
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "redirect failed", "error", err)
		h.writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	// 302 (Found) and not 301 (Moved Permanently): a browser can remember a
	// 301 and never ask us again. With 302 every click reaches the server,
	// so we can measure it. Lesson 12 compares the two.
	http.Redirect(w, r, url, http.StatusFound)
}

func (h *handler) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthTimeout)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		h.logger.WarnContext(ctx, "health check failed", "error", err)
		h.writeJSON(w, http.StatusServiceUnavailable, healthResponse{Status: "unavailable"})
		return
	}
	h.writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (h *handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, errorResponse{Error: message})
}

// writeJSON encodes body before it writes anything. If the encoding fails,
// the client still gets a clean 500 and not half of a response.
func (h *handler) writeJSON(w http.ResponseWriter, status int, body any) {
	data, err := json.Marshal(body)
	if err != nil {
		h.logger.Error("encode response failed", "error", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		// The client closed the connection. There is nobody to tell.
		h.logger.Warn("write response failed", "error", err)
	}
}
