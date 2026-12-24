package cloudflow

type SourceConfig struct {
	Provider        *string   `json:"provider,omitempty"`
	Ak              *string   `json:"ak,omitempty"`
	Sk              *string   `json:"sk,omitempty"`
	SessionToken    *string   `json:"sessionToken,omitempty"`
	Endpoint        *string   `json:"endpoint,omitempty"`
	Region          *string   `json:"region,omitempty"`
	Bucket          *string   `json:"bucket,omitempty"`
	Prefixes        []*string `json:"prefixes,omitempty"`
	ObjectBeginTime *int32    `json:"objectBeginTime,omitempty"`
	ObjectEndTime   *int32    `json:"objectEndTime,omitempty"`
	UrlList         *string   `json:"urlList,omitempty"`
	KeepPath        *int32    `json:"keepPath,omitempty"`
	ShareCode       *string   `json:"shareCode,omitempty"`
	ShareLink       *string   `json:"shareLink,omitempty"`
	AppID           *string   `json:"appID,omitempty"`
	SpaceToken      *string   `json:"spaceToken,omitempty"`
}
