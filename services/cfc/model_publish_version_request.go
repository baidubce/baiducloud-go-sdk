package cfc

type PublishVersionRequest struct {
	FunctionName *string `json:"-"`
	Description  *string `json:"Description,omitempty"`
	CodeSha256   *string `json:"CodeSha256,omitempty"`
}
