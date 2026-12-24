package cloudflow

type SourceConfigInfo struct {
	Provider        *string `json:"provider,omitempty"`
	Endpoint        *string `json:"endpoint,omitempty"`
	Region          *string `json:"region,omitempty"`
	Bucket          *string `json:"bucket,omitempty"`
	Prefix          *string `json:"prefix,omitempty"`
	ObjectBeginTime *int32  `json:"objectBeginTime,omitempty"`
	ObjectEndTime   *int32  `json:"objectEndTime,omitempty"`
	UrlList         *string `json:"urlList,omitempty"`
	KeepPath        *int32  `json:"keepPath,omitempty"`
}
