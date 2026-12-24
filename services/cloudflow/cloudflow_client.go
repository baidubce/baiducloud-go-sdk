package cloudflow

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

const ()

// CreateMigrationFromList
//
// PARAMS:
//   - request: the arguments to CreateMigrationFromList
//
// RETURNS:
//   - CreateMigrationFromListResponse: The return type of the CreateMigrationFromList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateMigrationFromList(request *CreateMigrationFromListRequest) (*CreateMigrationFromListResponse, error) {
	result := &CreateMigrationFromListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateMigrationFromListUri()).
		WithQueryParam("migrationFromList", "").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateMigrationTask
//
// PARAMS:
//   - request: the arguments to CreateMigrationTask
//
// RETURNS:
//   - CreateMigrationTaskResponse: The return type of the CreateMigrationTask interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateMigrationTask(request *CreateMigrationTaskRequest) (*CreateMigrationTaskResponse, error) {
	result := &CreateMigrationTaskResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateMigrationTaskUri()).
		WithQueryParam("migration", "").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteMigrationTask
//
// PARAMS:
//   - request: the arguments to DeleteMigrationTask
//
// RETURNS:
//   - DeleteMigrationTaskResponse: The return type of the DeleteMigrationTask interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteMigrationTask(request *DeleteMigrationTaskRequest) (*DeleteMigrationTaskResponse, error) {
	result := &DeleteMigrationTaskResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteMigrationTaskUri()).
		WithQueryParam("migration", "").
		WithQueryParamFilter("taskID", util.StringValue(request.TaskID)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetMigrationResult
//
// PARAMS:
//   - request: the arguments to GetMigrationResult
//
// RETURNS:
//   - GetMigrationResultResponse: The return type of the GetMigrationResult interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetMigrationResult(request *GetMigrationResultRequest) (*GetMigrationResultResponse, error) {
	result := &GetMigrationResultResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetMigrationResultUri()).
		WithQueryParam("resultMigration", "").
		WithQueryParamFilter("taskID", util.StringValue(request.TaskID)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetMigrationTask
//
// PARAMS:
//   - request: the arguments to GetMigrationTask
//
// RETURNS:
//   - GetMigrationTaskResponse: The return type of the GetMigrationTask interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetMigrationTask(request *GetMigrationTaskRequest) (*GetMigrationTaskResponse, error) {
	result := &GetMigrationTaskResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetMigrationTaskUri()).
		WithQueryParam("migration", "").
		WithQueryParamFilter("taskID", util.StringValue(request.TaskID)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListAgents
//
// PARAMS:
//   - request: the arguments to ListAgents
//
// RETURNS:
//   - ListAgentsResponse: The return type of the ListAgents interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListAgents() (*ListAgentsResponse, error) {
	result := &ListAgentsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListAgentsUri()).
		WithQueryParam("agentList", "").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListMigrationTasksSimple
//
// PARAMS:
//   - request: the arguments to ListMigrationTasksSimple
//
// RETURNS:
//   - ListMigrationTasksSimpleResponse: The return type of the ListMigrationTasksSimple interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListMigrationTasksSimple() (*ListMigrationTasksSimpleResponse, error) {
	result := &ListMigrationTasksSimpleResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListMigrationTasksSimpleUri()).
		WithQueryParam("migrationList", "").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// PauseMigrationTask
//
// PARAMS:
//   - request: the arguments to PauseMigrationTask
//
// RETURNS:
//   - PauseMigrationTaskResponse: The return type of the PauseMigrationTask interface.
//   - error: nil if success otherwise the specific error
func (c *Client) PauseMigrationTask(request *PauseMigrationTaskRequest) (*PauseMigrationTaskResponse, error) {
	result := &PauseMigrationTaskResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getPauseMigrationTaskUri()).
		WithQueryParam("pauseMigration", "").
		WithQueryParamFilter("taskID", util.StringValue(request.TaskID)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ResumeMigrationTask
//
// PARAMS:
//   - request: the arguments to ResumeMigrationTask
//
// RETURNS:
//   - ResumeMigrationTaskResponse: The return type of the ResumeMigrationTask interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ResumeMigrationTask(request *ResumeMigrationTaskRequest) (*ResumeMigrationTaskResponse, error) {
	result := &ResumeMigrationTaskResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getResumeMigrationTaskUri()).
		WithQueryParam("resumeMigration", "").
		WithQueryParamFilter("taskID", util.StringValue(request.TaskID)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// RetryMigrationTask
//
// PARAMS:
//   - request: the arguments to RetryMigrationTask
//
// RETURNS:
//   - RetryMigrationTaskResponse: The return type of the RetryMigrationTask interface.
//   - error: nil if success otherwise the specific error
func (c *Client) RetryMigrationTask(request *RetryMigrationTaskRequest) (*RetryMigrationTaskResponse, error) {
	result := &RetryMigrationTaskResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getRetryMigrationTaskUri()).
		WithQueryParam("retryMigration", "").
		WithQueryParamFilter("taskID", util.StringValue(request.TaskID)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}
