package response

// StandingInstructionDeleteResponse mirrors the Java DTO.
type StandingInstructionDeleteResponse struct {
	ResourceID *int64         `json:"resourceId,omitempty"`
	Changes    map[string]any `json:"changes,omitempty"`
}
