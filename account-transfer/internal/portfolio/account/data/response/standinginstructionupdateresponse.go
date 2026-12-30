package response

// StandingInstructionUpdateResponse mirrors the Java DTO.
type StandingInstructionUpdateResponse struct {
	ResourceID *int64         `json:"resourceId,omitempty"`
	Changes    map[string]any `json:"changes,omitempty"`
}
