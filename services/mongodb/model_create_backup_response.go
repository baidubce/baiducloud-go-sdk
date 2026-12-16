package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateBackupResponse struct {
	bce.BaseResponse
	BackupId *string `json:"backupId,omitempty"`
}
