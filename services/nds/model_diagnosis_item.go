package nds

type DiagnosisItem struct {
	ItemName       *string `json:"itemName,omitempty"`
	ItemStatus     *string `json:"itemStatus,omitempty"`
	AbnormalResult *string `json:"abnormalResult,omitempty"`
}
