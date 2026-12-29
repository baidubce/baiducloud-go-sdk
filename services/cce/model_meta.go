package cce

type Meta struct {
	Name              *string      `json:"name,omitempty"`
	CceType           *string      `json:"type,omitempty"`
	LatestVersion     *string      `json:"latestVersion,omitempty"`
	ShortIntroduction *string      `json:"shortIntroduction,omitempty"`
	DefaultParams     *string      `json:"defaultParams,omitempty"`
	InstallInfo       *InstallInfo `json:"installInfo,omitempty"`
}
