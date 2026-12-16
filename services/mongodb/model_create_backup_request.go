package mongodb

type CreateBackupRequest struct {
	DbInstanceId      *string `json:"-"`
	BackupMethod      *string `json:"backupMethod,omitempty"`
	BackupDescription *string `json:"backupDescription,omitempty"`
}
