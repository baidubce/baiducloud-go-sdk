package cce

type BidOption struct {
	BidMode       *string `json:"bidMode,omitempty"`
	BidPrice      *string `json:"bidPrice,omitempty"`
	BidTimeout    *int32  `json:"bidTimeout,omitempty"`
	BidReleaseEIP *bool   `json:"bidReleaseEIP,omitempty"`
	BidReleaseCDS *bool   `json:"bidReleaseCDS,omitempty"`
}
