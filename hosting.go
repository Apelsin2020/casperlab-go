package casperlab

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

type uploadBody struct {
	raw         []byte
	contentType string
}

var fileName = regexp.MustCompile(`^[^/\\\x00-\x1f"]+$`)

func upload(data map[string]any) (uploadBody, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	files := data["files"].([]any)
	if len(files) < 1 || len(files) > 20 {
		return uploadBody{}, errors.New("expected 1 to 20 files")
	}
	if err := writer.WriteField("path", data["path"].(string)); err != nil {
		return uploadBody{}, err
	}
	for _, item := range files {
		row, _ := item.(map[string]any)
		name, _ := row["name"].(string)
		encoded, ok := row["base64"].(string)
		if !ok || !fileName.MatchString(name) || name == "." || name == ".." {
			return uploadBody{}, errors.New("invalid file")
		}
		raw, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return uploadBody{}, err
		}
		part, err := writer.CreateFormFile("files[]", name)
		if err != nil {
			return uploadBody{}, err
		}
		if _, err = part.Write(raw); err != nil {
			return uploadBody{}, err
		}
	}
	if err := writer.Close(); err != nil {
		return uploadBody{}, err
	}
	return uploadBody{buf.Bytes(), writer.FormDataContentType()}, nil
}

func (c *Client) download(ctx context.Context, path string, params url.Values, signed bool) (any, error) {
	target := "https://lk.casperlab.ru/api/" + path
	if signed {
		prefix := strings.Join(strings.Split(target, "/")[:6], "/") + "/"
		target = params.Get("url")
		if !strings.HasPrefix(target, prefix) {
			return nil, errors.New("different hosting service")
		}
	} else {
		target += "?" + params.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, "GET", target, nil)
	if err != nil {
		return nil, errors.New("invalid download URL")
	}
	if !signed {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "casperlab-go/"+Version)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{resp.StatusCode, resp.Header.Get("Retry-After")}
	}
	var buf bytes.Buffer
	enc := base64.NewEncoder(base64.StdEncoding, &buf)
	if _, err := io.Copy(enc, resp.Body); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return map[string]string{"base64": buf.String()}, nil
}
