package apm

type DescribeExperimentStrategyStatisticsRequest struct {
	Id             *string `json:"id,omitempty"`
	BeginTimestamp *string `json:"beginTimestamp,omitempty"`
	EndTimestamp   *string `json:"endTimestamp,omitempty"`
}
