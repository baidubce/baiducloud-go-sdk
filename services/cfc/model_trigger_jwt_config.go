package cfc

type TriggerJwtConfig struct {
	Jwks            *TriggerJwks             `json:"jwks,omitempty"`
	TokenExtractors []*TriggerTokenExtractor `json:"tokenExtractors,omitempty"`
	ClaimMapping    []*TriggerClaimMapping   `json:"claimMapping,omitempty"`
	PathMatchMode   *string                  `json:"pathMatchMode,omitempty"`
	PathPatterns    []*string                `json:"pathPatterns,omitempty"`
}
