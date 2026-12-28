package apm

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSkillUploadForm(t *testing.T) {
	zip := []byte{'P', 'K', 3, 4, 0, 255}
	name, id, desc := "order", "sk-demo", "订单\n校验"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/apm" {
			t.Errorf("wrong route: %s %s", r.Method, r.URL.Path)
		}
		file, hdr, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			http.Error(w, "file missing", 400)
			return
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil || !bytes.Equal(data, zip) || hdr.Filename != "skill.zip" {
			t.Errorf("unexpected file: %s %v", hdr.Filename, err)
		}
		switch r.URL.Query().Get("action") {
		case "CreateSkill":
			if r.PostFormValue("name") != name {
				t.Error("name missing")
			}
		case "UpdateSkill":
			if r.PostFormValue("id") != id {
				t.Error("id missing")
			}
		default:
			t.Error("unexpected action")
		}
		if len(r.MultipartForm.Value) != 2 || r.PostFormValue("description") != desc {
			t.Error("unexpected text fields")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, "{\"success\":true,\"id\":\"sk-demo\"}")
	}))
	defer srv.Close()
	client, err := NewClient("mock", "mock", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	file := func() io.ReadCloser { return io.NopCloser(bytes.NewReader(zip)) }
	a, err := client.CreateSkill(&CreateSkillRequest{Name: &name, Description: &desc, File: file()})
	if err != nil || a.Id == nil || *a.Id != id {
		t.Fatalf("create: %+v %v", a, err)
	}
	b, err := client.UpdateSkill(&UpdateSkillRequest{Id: &id, Description: &desc, File: file()})
	if err != nil || b.Success == nil || !*b.Success {
		t.Fatalf("update: %+v %v", b, err)
	}
}

func TestSkillUploadSize(t *testing.T) {
	client, err := NewClient("mock", "mock", "http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	field := "demo"
	for _, n := range []int{0, maxSkillBytes + 1} {
		file := io.NopCloser(bytes.NewReader(make([]byte, n)))
		_, err := client.CreateSkill(&CreateSkillRequest{Name: &field, Description: &field, File: file})
		if err == nil || err.Error() != fmt.Sprintf("apm: Skill ZIP must contain 1 to %d bytes", maxSkillBytes) {
			t.Fatalf("length %d: %v", n, err)
		}
	}
}
