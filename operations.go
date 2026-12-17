package casperlab

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

//go:embed operations.json
var catalog []byte

type Operation struct {
	Method   string
	Path     string
	Required []string
	Fields   map[string]string
	Scope    string
	Patterns map[string]string
}

func Operations() map[string]Operation {
	var ops map[string]Operation
	if err := json.Unmarshal(catalog, &ops); err != nil {
		panic(err)
	}
	return ops
}

var segment = regexp.MustCompile("^[A-Za-z0-9_][A-Za-z0-9_.@+-]*$")

func validParam(kind string, v any) bool {
	if kind == "I" || kind == "B" {
		return v == nil || validParam(strings.ToLower(kind), v)
	}
	if kind == "r" {
		return validParam("b", v) || validParam("a", v)
	}
	switch value := v.(type) {
	case json.Number:
		_, err := value.Int64()
		return kind == "i" && err == nil
	case string:
		return kind == "s"
	case bool:
		return kind == "b"
	case []any:
		return kind == "a"
	case map[string]any:
		return kind == "o"
	}
	return false
}

// Execute sends a catalog request once. Confirm non-GET requests by name.
func (c *Client) Execute(ctx context.Context, name string, params map[string]any, confirmation string) (any, error) {
	spec, ok := Operations()[name]
	if !ok || (spec.Method != "GET" && confirmation != name) {
		return nil, fmt.Errorf("unknown or unconfirmed operation")
	}
	raw, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	var body map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&body); err != nil {
		return nil, err
	}
	for _, k := range spec.Required {
		if _, ok := body[k]; !ok {
			return nil, fmt.Errorf("missing %s", k)
		}
	}
	query := url.Values{}
	for k, v := range body {
		if !validParam(spec.Fields[k], v) {
			return nil, fmt.Errorf("invalid parameter %s", k)
		}
		if strings.HasSuffix(k, "_id") {
			id, _ := v.(json.Number).Int64()
			if id <= 0 {
				return nil, fmt.Errorf("invalid ID")
			}
		}
		if pattern, ok := spec.Patterns[k]; ok && !regexp.MustCompile("^"+pattern+"$").MatchString(fmt.Sprint(v)) {
			return nil, fmt.Errorf("invalid value: %s", k)
		}
		marker := "{" + k + "}"
		if strings.Contains(spec.Path, marker) {
			s := fmt.Sprint(v)
			if name == "download_attachment" && k == "filename" {
				if s == "" || s == "." || s == ".." || strings.ContainsAny(s, "/\\") || strings.IndexFunc(s, func(r rune) bool { return r < 32 }) >= 0 {
					return nil, fmt.Errorf("invalid attachment name")
				}
				s = url.PathEscape(s)
			} else if !segment.MatchString(s) {
				return nil, fmt.Errorf("invalid path parameter")
			}
			spec.Path = strings.ReplaceAll(spec.Path, marker, s)
			delete(body, k)
		} else if spec.Method == "GET" || name == "delete_file" {
			query.Set(k, fmt.Sprint(v))
		}
	}
	if confirm, ok := body["confirm"]; ok && confirm != true {
		return nil, fmt.Errorf("operation requires confirm=true")
	}
	if (name == "reinstall_vps" || name == "enter_rescue") && (body["iso_image_id"] == nil) == (body["image_id"] == nil) {
		return nil, fmt.Errorf("select exactly one image")
	}
	if name == "clone_vps" || name == "reinstall_vps" {
		password, _ := body["password"].(string)
		keys, _ := body["ssh_keys"].(string)
		if strings.TrimSpace(password) == "" && strings.TrimSpace(keys) == "" {
			return nil, fmt.Errorf("provide a password or public SSH key")
		}
	}
	if name == "format_disk" && strings.Contains(body["mount"].(string), "..") {
		return nil, fmt.Errorf("invalid mount path")
	}
	switch name {
	case "set_dnssec":
		if len(body) != 1 {
			return nil, fmt.Errorf("specify enabled or records")
		}
	case "download_site_export", "download_database_dump", "download_hosting_backup":
		return c.download(ctx, spec.Path, query, true)
	case "upload_files":
		data, err := upload(body)
		if err != nil {
			return nil, err
		}
		return send[any](ctx, c, spec.Method, spec.Path, nil, data)
	case "delete_file":
		return send[any](ctx, c, spec.Method, spec.Path, query, nil)
	}
	if strings.HasPrefix(name, "download_") {
		return c.download(ctx, spec.Path, query, false)
	}
	var payload any
	if spec.Method != "GET" && len(body) > 0 {
		payload = body
	}
	return send[any](ctx, c, spec.Method, spec.Path, query, payload)
}
