package apm

type DescribeLLMSessionTracesRequest struct {
	BeginDatetime *string `json:"beginDatetime,omitempty"`
	EndDatetime   *string `json:"endDatetime,omitempty"`
	SessionID     *string `json:"sessionID,omitempty"`
	Marker        *string `json:"marker,omitempty"`
}
