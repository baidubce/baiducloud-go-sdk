package rds

type MajorVersion struct {
	DbVersion          *string `json:"dbVersion,omitempty"`
	DbType             *string `json:"dbType,omitempty"`
	MinorVersion       *string `json:"minorVersion,omitempty"`
	RdsMinorVersion    *string `json:"rdsMinorVersion,omitempty"`
	FeatureDescription *string `json:"featureDescription,omitempty"`
}
