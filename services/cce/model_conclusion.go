package cce

type Conclusion struct {
	Result     *string `json:"result,omitempty"`
	Problem    *string `json:"problem,omitempty"`
	Cause      *string `json:"cause,omitempty"`
	Suggestion *string `json:"suggestion,omitempty"`
}
