package rds

type TurnOnOrOffThePublicNetworkRequest struct {
	SourceAppId        *string `json:"-"`
	RoGroupId          *string `json:"-"`
	PubliclyAccessible *bool   `json:"publiclyAccessible,omitempty"`
}
