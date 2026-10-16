package cfc

import (
	"encoding/json"
	"testing"
)

func TestExecutionResponsesUse64BitTimestamps(t *testing.T) {
	const timestamp int64 = 1640608416307
	payload := []byte(`{"startedTime":1640608416307,"stoppedTime":1640608416308}`)

	start := &StartExecutionResponse{}
	if err := json.Unmarshal(payload, start); err != nil {
		t.Fatal(err)
	}
	if start.StartedTime == nil || *start.StartedTime != timestamp {
		t.Fatalf("StartExecutionResponse.StartedTime = %v, want %d", start.StartedTime, timestamp)
	}

	stop := &StopExecutionResponse{}
	if err := json.Unmarshal(payload, stop); err != nil {
		t.Fatal(err)
	}
	if stop.StoppedTime == nil || *stop.StoppedTime != timestamp+1 {
		t.Fatalf("StopExecutionResponse.StoppedTime = %v, want %d", stop.StoppedTime, timestamp+1)
	}

	describe := &DescribeExecutionResponse{}
	if err := json.Unmarshal(payload, describe); err != nil {
		t.Fatal(err)
	}
	if describe.StartedTime == nil || *describe.StartedTime != timestamp {
		t.Fatalf("DescribeExecutionResponse.StartedTime = %v, want %d", describe.StartedTime, timestamp)
	}
}

func TestFunctionConfigurationDeadLetterTopic(t *testing.T) {
	configuration := &FunctionConfiguration{}
	if err := json.Unmarshal([]byte(`{"DeadLetterTopic":"topic-brn"}`), configuration); err != nil {
		t.Fatal(err)
	}
	if configuration.DeadLetterTopic == nil || *configuration.DeadLetterTopic != "topic-brn" {
		t.Fatalf("DeadLetterTopic = %v, want topic-brn", configuration.DeadLetterTopic)
	}
}

func TestGetExecutionHistoryResponseNestedEvents(t *testing.T) {
	const payload = `{"events":[{"costTime":86,"eventDetail":"{\"input\":{}}","eventId":"1","executionId":"execution-id","stateName":"state","time":1640608954782,"type":"ExecutionStarted"}],"executionName":"execution-name"}`
	response := &GetExecutionHistoryResponse{}
	if err := json.Unmarshal([]byte(payload), response); err != nil {
		t.Fatal(err)
	}
	if len(response.Events) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(response.Events))
	}
	event := response.Events[0]
	if event.CostTime == nil || *event.CostTime != 86 {
		t.Fatalf("event.CostTime = %v, want 86", event.CostTime)
	}
	if event.Time == nil || *event.Time != 1640608954782 {
		t.Fatalf("event.Time = %v, want 1640608954782", event.Time)
	}
	if response.ExecutionName == nil || *response.ExecutionName != "execution-name" {
		t.Fatalf("ExecutionName = %v, want execution-name", response.ExecutionName)
	}
}
