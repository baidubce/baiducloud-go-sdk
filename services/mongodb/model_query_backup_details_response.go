package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryBackupDetailsResponse struct {
	bce.BaseResponse
	BackupId          *string `json:"backupId,omitempty"`
	BackupSize        *string `json:"backupSize,omitempty"`
	BackupMethod      *string `json:"backupMethod,omitempty"`
	BakupMode         *string `json:"bakupMode,omitempty"`
	BackupType        *string `json:"backupType,omitempty"`
	BackupStatus      *string `json:"backupStatus,omitempty"`
	BackupStartTime   *string `json:"backupStartTime,omitempty"`
	BackupEndTime     *string `json:"backupEndTime,omitempty"`
	DownloadUrl       *string `json:"downloadUrl,omitempty"`
	DownloadExpires   *string `json:"downloadExpires,omitempty"`
	BackupDescription *string `json:"backupDescription,omitempty"`
}
