package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetDiagnosisReportDetailResponse struct {
	bce.BaseResponse
	TaskId        *string                                    `json:"taskId,omitempty"`
	DiagnosisType *string                                    `json:"diagnosisType,omitempty"`
	Completed     *bool                                      `json:"completed,omitempty"`
	TaskResult    *string                                    `json:"taskResult,omitempty"`
	StartTime     *string                                    `json:"startTime,omitempty"`
	EndTime       *string                                    `json:"endTime,omitempty"`
	ItemsCount    *int32                                     `json:"itemsCount,omitempty"`
	Target        *Target                                    `json:"target,omitempty"`
	ReportItems   *map[string]map[string]DiagnosisReportItem `json:"reportItems,omitempty"`
	Conclusion    *Conclusion                                `json:"conclusion,omitempty"`
}
