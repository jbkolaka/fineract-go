package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// --- Domain & Service Interfaces ---

type StandingInstructionHistoryReadService interface {
	RetrieveAll(ctx context.Context, dto StandingInstructionDTO) (Page[StandingInstructionHistoryData], error)
}

// --- Handler Struct & Constructor ---

type StandingInstructionHistoryHandler struct {
	readService  StandingInstructionHistoryReadService
	sqlValidator SQLValidator
}

func NewStandingInstructionHistoryHandler(
	readService StandingInstructionHistoryReadService,
	sqlValidator SQLValidator,
) *StandingInstructionHistoryHandler {
	return &StandingInstructionHistoryHandler{
		readService:  readService,
		sqlValidator: sqlValidator,
	}
}

func (h *StandingInstructionHistoryHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/standinginstructionrunhistory", h.RetrieveAll)
}

// --- HTTP Handlers ---

func (h *StandingInstructionHistoryHandler) RetrieveAll(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	externalID := q.Get("externalId")
	orderBy := q.Get("orderBy")
	sortOrder := q.Get("sortOrder")

	if err := h.validateSQLInputs(orderBy, sortOrder, externalID); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	rawDateFormat := strings.TrimSpace(q.Get("dateFormat"))
	locale := strings.TrimSpace(q.Get("locale"))

	startDateRange, err := parseFineractDateParam("fromDate", q.Get("fromDate"), rawDateFormat, locale)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	endDateRange, err := parseFineractDateParam("toDate", q.Get("toDate"), rawDateFormat, locale)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	searchParams := SearchParameters{
		ExternalID: externalID,
		Offset:     parseQueryInt(q.Get("offset")),
		Limit:      parseQueryInt(q.Get("limit")),
		OrderBy:    orderBy,
		SortOrder:  sortOrder,
	}

	dto := StandingInstructionDTO{
		SearchParameters: searchParams,
		TransferType:     parseQueryInt(q.Get("transferType")),
		ClientName:       q.Get("clientName"),
		ClientID:         parseQueryInt64(q.Get("clientId")),
		FromAccountID:    parseQueryInt64(q.Get("fromAccountId")),
		FromAccountType:  parseQueryInt(q.Get("fromAccountType")),
		StartDateRange:   startDateRange,
		EndDateRange:     endDateRange,
	}

	page, err := h.readService.RetrieveAll(r.Context(), dto)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, page)
}

// --- Helper Functions ---

func (h *StandingInstructionHistoryHandler) validateSQLInputs(inputs ...string) error {
	if h.sqlValidator == nil {
		return nil
	}
	for _, in := range inputs {
		if in != "" {
			if err := h.sqlValidator.Validate(in); err != nil {
				return err
			}
		}
	}
	return nil
}

// parseFineractDateParam converts Fineract's Java DateTimeFormatter patterns (e.g., "dd MMMM yyyy", "yyyy-MM-dd")
// into Go time.Parse layouts and parses the query parameter into a *time.Time.
func parseFineractDateParam(paramName, rawDate, rawDateFormat, _ string) (*time.Time, error) {
	rawDate = strings.TrimSpace(rawDate)
	if rawDate == "" {
		return nil, nil
	}

	layout := time.DateOnly // Default ISO "2006-01-02" if dateFormat is omitted
	if rawDateFormat != "" {
		layout = javaDateFormatToGoLayout(rawDateFormat)
	}

	parsed, err := time.Parse(layout, rawDate)
	if err != nil {
		return nil, fmt.Errorf("invalid %s (%q) for dateFormat %q: %w", paramName, rawDate, rawDateFormat, err)
	}
	return &parsed, nil
}

func javaDateFormatToGoLayout(javaFmt string) string {
	replacer := strings.NewReplacer(
		"yyyy", "2006",
		"yy", "06",
		"MMMM", "January",
		"MMM", "Jan",
		"MM", "01",
		"M", "1",
		"dd", "02",
		"d", "2",
	)
	return replacer.Replace(javaFmt)
}
