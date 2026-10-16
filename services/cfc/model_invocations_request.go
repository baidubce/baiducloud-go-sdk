package cfc

type InvocationsRequest struct {
	FunctionName   *string `json:"-"`
	InvocationType *string `json:"-"`
	LogType        *string `json:"-"`
	Qualifier      *string `json:"-"`
	// Payload is encoded directly as the invocation request body.
	Payload interface{} `json:"-"`
}
