package cfc

import "io"

type InvocationsRequest struct {
	FunctionName   *string       `json:"-"`
	InvocationType *string       `json:"-"`
	LogType        *string       `json:"-"`
	Qualifier      *string       `json:"-"`
	Body           io.ReadCloser `json:"-"`
}
