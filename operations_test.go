package casperlab

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestOperations(t *testing.T) {
	raw, err := os.ReadFile("hosting.json")
	var fixtures map[string]map[string]any
	if err != nil || json.Unmarshal(raw, &fixtures) != nil || len(fixtures) != 84 {
		t.Fatal("hosting fixtures")
	}
	raw, err = os.ReadFile("portal.json")
	if err != nil || json.Unmarshal(raw, &fixtures) != nil || len(fixtures) != 136 {
		t.Fatal("portal fixtures")
	}
	for name, spec := range Operations() {
		t.Run(name, func(t *testing.T) {
			params := map[string]any{}
			path := "/api/" + spec.Path
			for _, k := range spec.Required {
				v := map[string]any{"s": "x", "i": 7, "a": []any{}, "b": true, "o": map[string]any{}}[spec.Fields[k]]
				if value, ok := map[string]any{"cpu": 80, "mem": 85, "disk": 90, "mode": "hourly", "billing_period": 3}[k]; ok {
					v = value
				}
				params[k] = v
				s := "x"
				if v == 7 {
					s = "7"
				}
				path = strings.ReplaceAll(path, "{"+k+"}", s)
			}
			if name == "reinstall_vps" || name == "enter_rescue" {
				params["iso_image_id"] = 2
			}
			if name == "reinstall_vps" || name == "clone_vps" {
				params["ssh_keys"] = "public-test-key"
			}
			if name == "format_disk" {
				params["mount"] = "/mnt/data"
			}
			if name == "set_speed" {
				params["mbps"] = 500
			}
			if name == "import_iso" {
				params["url"] = "https://example.org/demo.iso"
			}
			if f, ok := fixtures[name]; ok {
				params = f
				path = "/api/" + spec.Path
				for k, v := range f {
					path = strings.ReplaceAll(path, "{"+k+"}", fmt.Sprint(v))
				}
				if signed, ok := f["url"]; ok {
					u, _ := url.Parse(signed.(string))
					path = u.Path
				}
			}
			calls := 0
			c := mock(t, func(r *http.Request) (int, string) {
				calls++
				if name == "upload_files" {
					if err := r.ParseMultipartForm(1024); err != nil || r.MultipartForm.File["files[]"][0].Filename != "demo.txt" {
						t.Fatal("invalid multipart upload")
					}
				}
				if name == "delete_file" && (r.Body != nil || r.URL.Query().Get("path") != params["path"]) {
					t.Fatal("expected query")
				}
				if name == "disk_quote" && (r.URL.RawQuery != "size_gb=7" || r.Body != nil) {
					t.Fatal("expected query only")
				}
				if r.Method != spec.Method || r.URL.Path != path {
					t.Fatal(r.Method, r.URL.Path)
				}
				return 200, "{}"
			})
			if spec.Method != "GET" {
				if _, err := c.Execute(context.Background(), name, params, ""); err == nil {
					t.Fatal("missing confirmation")
				}
			}
			if _, err := c.Execute(context.Background(), name, params, name); err != nil || calls != 1 {
				t.Fatal(err, calls)
			}
		})
	}
}
