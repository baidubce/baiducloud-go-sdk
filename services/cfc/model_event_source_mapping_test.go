package cfc

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

func TestEventSourceMappingModel(t *testing.T) {
	request := &CreateEventSourceMappingRequest{
		Type: util.PtrString("rocketmq"), ClusterID: util.PtrString("rocketmq-test"),
		ConsumerGroupID: util.PtrString("group"), Enabled: util.PtrBool(false),
	}
	data, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(data, &body); err != nil {
		t.Fatal(err)
	}
	if body["ClusterID"] != "rocketmq-test" || body["ConsumerGroupId"] != "group" || body["Enabled"] != false {
		t.Fatalf("unexpected request JSON: %s", data)
	}

	var mapping EventSourceMapping
	if err := json.Unmarshal([]byte(`{"UUID":"u","clusterID":"rocketmq-test","State":"Disabled"}`), &mapping); err != nil {
		t.Fatal(err)
	}
	if util.StringValue(mapping.UUID) != "u" || util.StringValue(mapping.ClusterID) != "rocketmq-test" {
		t.Fatalf("unexpected response model: %+v", mapping)
	}
}

func TestEventSourceMappingURIs(t *testing.T) {
	if got := getEventSourceMappingsUri(); got != "/v1/event-source-mappings" {
		t.Fatalf("unexpected collection URI: %s", got)
	}
	if got := getEventSourceMappingUri("u"); got != "/v1/event-source-mappings/u" {
		t.Fatalf("unexpected resource URI: %s", got)
	}
}

func TestEventSourceMappingClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/event-source-mappings":
			_, _ = w.Write([]byte(`{"UUID":"mapping-id"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/event-source-mappings":
			if r.URL.RawQuery != "" {
				if got := r.URL.Query().Get("FunctionName"); got != "test-function" {
					t.Errorf("FunctionName = %q, want test-function", got)
				}
				if got := r.URL.Query().Get("MaxItems"); got != "10" {
					t.Errorf("MaxItems = %q, want 10", got)
				}
			}
			_, _ = w.Write([]byte(`{"EventSourceMappings":[{"UUID":"mapping-id"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/event-source-mappings/mapping-id":
			_, _ = w.Write([]byte(`{"UUID":"mapping-id"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v1/event-source-mappings/mapping-id":
			_, _ = w.Write([]byte(`{"UUID":"mapping-id"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/event-source-mappings/mapping-id":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
			http.Error(w, "unexpected request", http.StatusNotFound)
		}
	}))
	defer server.Close()

	client, err := NewClient("test-ak", "test-sk", server.URL)
	if err != nil {
		t.Fatal(err)
	}

	created, err := client.CreateEventSourceMapping(&CreateEventSourceMappingRequest{})
	if err != nil || util.StringValue(created.UUID) != "mapping-id" {
		t.Fatalf("CreateEventSourceMapping() = (%+v, %v)", created, err)
	}

	got, err := client.GetEventSourceMapping(&GetEventSourceMappingRequest{UUID: util.PtrString("mapping-id")})
	if err != nil || util.StringValue(got.UUID) != "mapping-id" {
		t.Fatalf("GetEventSourceMapping() = (%+v, %v)", got, err)
	}

	maxItems := 10
	listed, err := client.ListEventSourceMappings(&ListEventSourceMappingsRequest{
		FunctionName: util.PtrString("test-function"),
		MaxItems:     &maxItems,
	})
	if err != nil || len(listed.EventSourceMappings) != 1 {
		t.Fatalf("ListEventSourceMappings() = (%+v, %v)", listed, err)
	}
	if _, err := client.ListEventSourceMappings(nil); err != nil {
		t.Fatalf("ListEventSourceMappings(nil) error = %v", err)
	}

	updated, err := client.UpdateEventSourceMapping(&UpdateEventSourceMappingRequest{
		UUID: util.PtrString("mapping-id"),
	})
	if err != nil || util.StringValue(updated.UUID) != "mapping-id" {
		t.Fatalf("UpdateEventSourceMapping() = (%+v, %v)", updated, err)
	}

	if err := client.DeleteEventSourceMapping(&DeleteEventSourceMappingRequest{
		UUID: util.PtrString("mapping-id"),
	}); err != nil {
		t.Fatalf("DeleteEventSourceMapping() error = %v", err)
	}
}
