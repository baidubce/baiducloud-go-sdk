package rds

type RdsMinorVersionList struct {
	DbVersion          *string `json:"dbVersion,omitempty"`
	MinorVersion       *string `json:"minorVersion,omitempty"`
	RdsMinorVersion    *string `json:"rdsMinorVersion,omitempty"`
	FeatureDescription *string `json:"featureDescription,omitempty"`
}
