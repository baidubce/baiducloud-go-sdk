package bls

type ModifyTaskV3Request struct {
	TaskID *string `json:"-"`
	Start  *string `json:"-"`
	Pause  *string `json:"-"`
	Delete *string `json:"-"`
}
