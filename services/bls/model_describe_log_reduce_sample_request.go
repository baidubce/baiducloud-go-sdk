package bls

type DescribeLogReduceSampleRequest struct {
	Action        *string `json:"-"`
	Id            *string `json:"id,omitempty"`
	Pattern       *string `json:"pattern,omitempty"`
	PatternRegexp *string `json:"patternRegexp,omitempty"`
	StartDateTime *string `json:"startDateTime,omitempty"`
	EndDateTime   *string `json:"endDateTime,omitempty"`
	Limit         *int32  `json:"limit,omitempty"`
}
