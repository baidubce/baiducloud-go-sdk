package mongodb

type LogFile struct {
	Name               *string `json:"name,omitempty"`
	StartTime          *string `json:"startTime,omitempty"`
	EndTime            *string `json:"endTime,omitempty"`
	Size               *int32  `json:"size,omitempty"`
	DownloadUrl        *string `json:"downloadUrl,omitempty"`
	DownloadExpires    *int32  `json:"downloadExpires,omitempty"`
	DownloadExpireTime *string `json:"downloadExpireTime,omitempty"`
}
