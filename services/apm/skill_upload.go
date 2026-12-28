package apm

import (
	"bytes"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/textproto"
	"path"
	"strings"

	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
)

const maxSkillBytes = 10 * 1024 * 1024

// uploadSkill reads at most the service limit plus one byte. The caller owns file.
func (c *Client) uploadSkill(uri, action, key string, value, description *string, file io.Reader, result interface{}) error {
	if value == nil || *value == "" || description == nil || *description == "" || file == nil {
		return fmt.Errorf("apm: %s, description and file are required", key)
	}
	name := "skill.zip"
	if named, ok := file.(interface{ Name() string }); ok && named.Name() != "" {
		name = path.Base(strings.ReplaceAll(named.Name(), "\\", "/"))
	}
	if !strings.EqualFold(path.Ext(name), ".zip") || strings.ContainsAny(name, "\r\n\x00") {
		return fmt.Errorf("apm: expected a ZIP filename")
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField(key, *value); err != nil {
		return err
	}
	if err := form.WriteField("description", *description); err != nil {
		return err
	}
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{"name": "file", "filename": name}))
	header.Set("Content-Type", "application/zip")
	part, err := form.CreatePart(header)
	if err != nil {
		return err
	}
	n, err := io.Copy(part, io.LimitReader(file, maxSkillBytes+1))
	if err != nil {
		return fmt.Errorf("apm: cannot read Skill ZIP: %w", err)
	}
	if n == 0 || n > maxSkillBytes {
		return fmt.Errorf("apm: Skill ZIP must contain 1 to %d bytes", maxSkillBytes)
	}
	if err := form.Close(); err != nil {
		return err
	}
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(uri).
		WithQueryParamFilter("action", action).
		WithHeader("Content-Type", form.FormDataContentType()).
		WithBodyReader(&body).
		WithResult(result).
		Do()
}
