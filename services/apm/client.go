package apm

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
)

const (
	DEFAULT_ENDPOINT = "apm." + bce.DEFAULT_REGION + ".baidubce.com"

	CONSTANT_V1 = "v1"

	CONSTANT_APM = "apm"

	CONSTANT_QUERY = "query"

	CONSTANT_ALARM = "alarm"
)

// Client of apm service is a kind of BceClient, so derived from BceClient
type Client struct {
	*bce.BceClient
}

func NewClient(ak, sk, endPoint string) (*Client, error) {
	if len(endPoint) == 0 {
		endPoint = DEFAULT_ENDPOINT
	}
	client, err := bce.NewBceClientWithAkSk(ak, sk, endPoint)
	if err != nil {
		return nil, err
	}
	return &Client{client}, nil
}

func getAddAnnotationQueueItemsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getApmCreateAlarmPolicyUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getApmDeleteAlarmPolicyUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getApmDescribeAlarmUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_ALARM
}
func getApmDescribeAlarmMetricsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_ALARM
}
func getApmDescribeAlarmPoliciesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getApmDescribeAlarmPolicyUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getApmDescribeAlarmsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_ALARM
}
func getApmExportAlarmPoliciesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getApmUpdateAlarmPolicyUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getApmUpdateAlarmPolicyActionUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getApmUpdateAlarmPolicyStateUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getBindServiceTagUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getCompareExperimentResultsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getCopyDatasetRecordsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getCreateAgentApiUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getCreateAnnotationQueueUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getCreateDatasetUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getCreateDatasetRecordsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getCreateEvaluationLLMApiUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getCreateEvaluationRunUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getCreateEvaluationStrategyUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getCreateEvaluatorUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getCreateExperimentRunUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getCreateExperimentStrategyUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getCreateScoreConfigUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getCreateSkillUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDeleteAgentApiUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDeleteAnnotationQueueUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDeleteAnnotationQueueItemsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDeleteDatasetUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDeleteDatasetRecordsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDeleteEvaluationLLMApiUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDeleteEvaluationStrategyUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDeleteEvaluatorUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDeleteExperimentRunsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDeleteExperimentStrategyUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDeletePipelinesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDeleteServicesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDeleteSkillUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeAgentApiUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeAgentApisUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeAgentMetricDataUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeAnnotationUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeAnnotationQueueUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeAnnotationQueueAnnotatorsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeAnnotationQueueItemsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeAnnotationQueuesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeDatasetUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeDatasetRecordsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeDatasetsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeDatasourceSchemasUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeDbStatementUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeDefaultConfigUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeDimensionValuesUri(Action string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeEnvUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeEvaluationLLMApiUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeEvaluationLLMApisUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeEvaluationResultUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeEvaluationResultGroupsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeEvaluationResultsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeEvaluationRunUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeEvaluationRunOverviewUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeEvaluationRunsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeEvaluationStrategiesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeEvaluationStrategyUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeEvaluatorUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeEvaluatorTagsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeEvaluatorsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeExceptionsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeExperimentResultsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeExperimentResultsStatisticsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeExperimentRunUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeExperimentRunsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeExperimentStrategiesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeExperimentStrategyUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeExperimentStrategyStatisticsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeLLMDimensionValuesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeLLMMetricDataUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeLLMServicesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeLLMSessionUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeLLMSessionTracesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeLLMSessionsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeLLMSessionsStatisticsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeLLMSpansUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeLLMTraceUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeLLMTracesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeLLMTracesStatisticsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeLLMUsersUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeMetricDataUri(Action string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribePipelineUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribePipelineStatUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribePipelinesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeRetentionLimitUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeScoreConfigUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeScoreConfigsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeServiceConfigUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeServicesMetricsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeServicesNamesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeSkillUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeSkillsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getDescribeSpanFieldValuesUri(Action string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeSpansUri(Action string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeTopologyUri(Action string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeTraceUri(Action string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeTraceMetricDataUri(Action string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeTrajectoriesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeTrajectoryUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getDescribeTrajectoryPipelineUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getExportAnnotationQueueItemsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getExportCompareExperimentResultsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getExportDatasetRecordsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getExportExperimentResultsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getExportTrajectoriesUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM + bce.URI_PREFIX + CONSTANT_QUERY
}
func getPreviewDatasetRecordsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getSaveAnnotationUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateAgentApiUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateAnnotationQueueUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateDatasetUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateDatasetRecordsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateEvaluationLLMApiUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateEvaluationRunStatusUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateEvaluationStrategyUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateEvaluatorUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateExperimentRunUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateExperimentRunStatisticsDeltaUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateExperimentStrategyUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdatePipelineStateUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateScoreConfigUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateServiceConfigUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateSkillUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getUpdateTrajectoryPipelineStateUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
func getValidateEvaluationLLMApiUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_APM
}
