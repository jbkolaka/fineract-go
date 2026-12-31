package batchcobsvc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/jbkolaka/fineract-go/batch-cob/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5/pgtype"
)

type BatchRequest struct {
	RequestID   int64             `json:"requestId"`
	RelativeURL string            `json:"relativeUrl"`
	Method      string            `json:"method"`
	Headers     []BatchHeader     `json:"headers,omitempty"`
	Reference   *int64            `json:"reference,omitempty"`
	Body        string            `json:"body,omitempty"`
}

type BatchHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type BatchResponse struct {
	RequestID  int64         `json:"requestId"`
	StatusCode int           `json:"statusCode"`
	Headers    []BatchHeader `json:"headers,omitempty"`
	Body       string        `json:"body"`
}

// BatchDispatcher executes a resolved single sub-request in the batch.
type BatchDispatcher interface {
	Dispatch(ctx context.Context, req BatchRequest) BatchResponse
}

var jsonPathRefRe = regexp.MustCompile(`\$\.([a-zA-Z0-9_]+)`)

// OrderBatchRequests returns requests in topological execution order and detects missing refs or cycles.
func OrderBatchRequests(reqs []BatchRequest) ([]BatchRequest, error) {
	byID := make(map[int64]BatchRequest, len(reqs))
	for _, r := range reqs {
		if _, dup := byID[r.RequestID]; dup {
			return nil, &core.PlatformApiDataValidationException{
				Errors: []core.ApiParameterError{
					core.ParameterError("validation.msg.batch.duplicate.requestId", fmt.Sprintf("Duplicate requestId %d.", r.RequestID), "requestId"),
				},
			}
		}
		byID[r.RequestID] = r
	}
	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)
	state := make(map[int64]int, len(reqs))
	ordered := make([]BatchRequest, 0, len(reqs))

	var visit func(id int64) error
	visit = func(id int64) error {
		switch state[id] {
		case visited:
			return nil
		case visiting:
			return &core.PlatformApiDataValidationException{
				Errors: []core.ApiParameterError{
					core.ParameterError("validation.msg.batch.cycle.detected", "Circular dependency detected in batch requests.", "reference"),
				},
			}
		}
		state[id] = visiting
		req := byID[id]
		if req.Reference != nil {
			if _, ok := byID[*req.Reference]; !ok {
				return &core.PlatformApiDataValidationException{
					Errors: []core.ApiParameterError{
						core.ParameterError("validation.msg.batch.reference.missing", fmt.Sprintf("Referenced requestId %d not found.", *req.Reference), "reference"),
					},
				}
			}
			if err := visit(*req.Reference); err != nil {
				return err
			}
		}
		state[id] = visited
		ordered = append(ordered, req)
		return nil
	}

	for _, r := range reqs {
		if err := visit(r.RequestID); err != nil {
			return nil, err
		}
	}
	return ordered, nil
}

// SubstituteJSONPath replaces top-level $.field placeholders in text using fields from refBodyJSON.
func SubstituteJSONPath(text, refBodyJSON string) string {
	if !strings.Contains(text, "$.") || strings.TrimSpace(refBodyJSON) == "" {
		return text
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(refBodyJSON), &obj); err != nil {
		return text
	}
	return jsonPathRefRe.ReplaceAllStringFunc(text, func(match string) string {
		key := strings.TrimPrefix(match, "$.")
		val, ok := obj[key]
		if !ok || val == nil {
			return match
		}
		return fmt.Sprintf("%v", val)
	})
}

type BatchService struct {
	store      *postgres.Store
	dispatcher BatchDispatcher
}

func NewBatchService(store *postgres.Store, dispatcher BatchDispatcher) *BatchService {
	return &BatchService{store: store, dispatcher: dispatcher}
}

func (s *BatchService) Execute(ctx context.Context, user *security.AuthenticatedUser, reqs []BatchRequest, enclosing bool) ([]BatchResponse, error) {
	if err := user.ValidateHasCreatePermission("BATCH"); err != nil {
		return nil, err
	}
	ordered, err := OrderBatchRequests(reqs)
	if err != nil {
		return nil, err
	}
	responses := make([]BatchResponse, 0, len(ordered))
	respBodyByID := make(map[int64]string, len(ordered))
	var succeeded, failed int32
	for _, r := range ordered {
		resolved := r
		if r.Reference != nil {
			refBody := respBodyByID[*r.Reference]
			resolved.RelativeURL = SubstituteJSONPath(r.RelativeURL, refBody)
			resolved.Body = SubstituteJSONPath(r.Body, refBody)
		}
		var resp BatchResponse
		if s.dispatcher != nil {
			resp = s.dispatcher.Dispatch(ctx, resolved)
		} else {
			payload, _ := json.Marshal(map[string]any{
				"relativeUrl": resolved.RelativeURL,
				"method":      resolved.Method,
				"status":      "ACCEPTED",
			})
			resp = BatchResponse{
				RequestID:  resolved.RequestID,
				StatusCode: http.StatusAccepted,
				Body:       string(payload),
			}
		}
		respBodyByID[r.RequestID] = resp.Body
		responses = append(responses, resp)
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			succeeded++
		} else {
			failed++
			if enclosing {
				break
			}
		}
	}
	status := "COMPLETED"
	if failed > 0 {
		status = "PARTIAL_FAILURE"
		if enclosing {
			status = "FAILED"
		}
	}
	_, _ = s.store.Query.CreateBatchExecution(ctx, postgres.CreateBatchExecutionParams{
		EnclosingTransaction: enclosing,
		TotalRequests:        int32(len(ordered)),
		SucceededRequests:    succeeded,
		FailedRequests:       failed,
		Status:               status,
		CreatedBy:            pgtype.Int8{Int64: user.Data.UserID, Valid: user.Data.UserID > 0},
	})
	return responses, nil
}
