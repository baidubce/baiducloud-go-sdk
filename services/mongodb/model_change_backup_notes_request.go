package mongodb

type ChangeBackupNotesRequest struct {
	DbInstanceId      *string `json:"-"`
	BackupId          *string `json:"-"`
	BackupDescription *string `json:"backupDescription,omitempty"`
}
