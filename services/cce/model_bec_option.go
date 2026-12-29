package cce

type BECOption struct {
	BecRegion          *string `json:"becRegion,omitempty"`
	BecCity            *string `json:"becCity,omitempty"`
	BecServiceProvider *string `json:"becServiceProvider,omitempty"`
}
