package uiapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/saim-sahabir/ngatex/internal/storage"
)

func (s *Server) handleListAuditLogs(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	limit := 100
	if limitStr != "" {
		if val, err := strconv.Atoi(limitStr); err == nil {
			limit = val
		}
	}

	action := r.URL.Query().Get("action")
	actor := r.URL.Query().Get("actor")
	sinceStr := r.URL.Query().Get("since")

	var since time.Time
	if sinceStr != "" {
		if t, err := time.Parse(time.RFC3339, sinceStr); err == nil {
			since = t
		} else if t, err := time.Parse("2006-01-02 15:04:05", sinceStr); err == nil {
			since = t
		}
	}

	filter := storage.AuditLogFilter{
		Limit:  limit,
		Action: action,
		Actor:  actor,
		Since:  since,
	}

	entries, err := s.store.ListAuditLogsFiltered(r.Context(), filter)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, entries)
}
