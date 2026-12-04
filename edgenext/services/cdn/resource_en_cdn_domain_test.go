package cdn

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/edgenextapisdk/terraform-provider-edgenext/edgenext/connectivity"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestResourceEdgenextCdnDomainConfigPermissionDescriptions(t *testing.T) {
	resource := ResourceEdgenextCdnDomainConfig()
	configSchema, ok := resource.Schema["config"].Elem.(*schema.Resource)
	if !ok {
		t.Fatal("expected config schema to be a nested resource")
	}

	allowed := []string{
		"add_response_head",
		"https",
		"origin",
		"origin_host",
		"add_back_source_head",
		"cache_rule",
		"cache_rule_list",
		"deny_url",
		"ip_black_list",
		"referer",
		"ip_white_list",
	}
	for _, name := range allowed {
		description := configSchema.Schema[name].Description
		if strings.Contains(description, "Permission required") {
			t.Errorf("config.%s should not require a permission note", name)
		}
	}

	requiresPermission := []string{
		"cache_share",
		"head_control",
		"timeout",
		"connect_timeout",
		"speed_limit",
		"rate_limit",
		"compress_response",
	}
	for _, name := range requiresPermission {
		description := configSchema.Schema[name].Description
		if !strings.Contains(description, "Permission required") {
			t.Errorf("config.%s should include the permission note", name)
		}
	}
}

func newCdnTestClient(t *testing.T, server *httptest.Server) *connectivity.EdgeNextClient {
	t.Helper()

	config := &connectivity.Config{
		AccessKey: "test-key",
		SecretKey: "test-secret",
		Endpoint:  server.URL,
	}
	client, err := config.Client()
	if err != nil {
		t.Fatalf("failed to create test client: %v", err)
	}
	return client
}

func cdnDomainConfigTestData(t *testing.T, domain string) *schema.ResourceData {
	t.Helper()

	return schema.TestResourceDataRaw(t, ResourceEdgenextCdnDomainConfig().Schema, map[string]interface{}{
		"domain": domain,
		"area":   "global",
		"type":   "page",
		"config": []interface{}{
			map[string]interface{}{
				"origin": []interface{}{
					map[string]interface{}{
						"default_master": "origin.example.com",
						"origin_mode":    "default",
					},
				},
			},
		},
	})
}

func TestWaitForDomainDeleted(t *testing.T) {
	var getCalls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet || r.URL.Path != "/v2/domain" {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		if atomic.AddInt32(&getCalls, 1) == 1 {
			fmt.Fprint(w, `{"code":0,"data":[{"domain":"wait.example.com","status":"serving"}]}`)
			return
		}
		fmt.Fprint(w, `{"code":0,"data":[]}`)
	}))
	defer server.Close()

	service := NewCdnService(newCdnTestClient(t, server))
	if err := waitForDomainDeleted(service, "wait.example.com", time.Second, 10*time.Millisecond); err != nil {
		t.Fatalf("waitForDomainDeleted() error = %v", err)
	}
	if got := atomic.LoadInt32(&getCalls); got < 2 {
		t.Fatalf("expected at least 2 GET calls, got %d", got)
	}
}

func TestWaitForDomainDeletedAlreadyDeleted(t *testing.T) {
	var getCalls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		atomic.AddInt32(&getCalls, 1)
		fmt.Fprint(w, `{"code":0,"data":[{"domain":"deleted.example.com","status":"deleted"}]}`)
	}))
	defer server.Close()

	service := NewCdnService(newCdnTestClient(t, server))
	if err := waitForDomainDeleted(service, "deleted.example.com", time.Second, 10*time.Millisecond); err != nil {
		t.Fatalf("waitForDomainDeleted() error = %v", err)
	}
	if got := atomic.LoadInt32(&getCalls); got != 1 {
		t.Fatalf("expected 1 GET call, got %d", got)
	}
}

func TestResourceDomainConfigCreateRollbackSuccess(t *testing.T) {
	var deleteCalls int32
	var getCalls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v2/domain":
			fmt.Fprint(w, `{"code":0}`)
		case r.Method == http.MethodPost && r.URL.Path == "/v2/domain/config":
			fmt.Fprint(w, `{"code":1001,"msg":"config failed"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/v2/domain":
			atomic.AddInt32(&deleteCalls, 1)
			fmt.Fprint(w, `{"code":0}`)
		case r.Method == http.MethodGet && r.URL.Path == "/v2/domain":
			atomic.AddInt32(&getCalls, 1)
			fmt.Fprint(w, `{"code":0,"data":[]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := newCdnTestClient(t, server)
	d := cdnDomainConfigTestData(t, "rollback.example.com")
	err := resourceDomainConfigCreate(d, client)
	if err == nil {
		t.Fatal("expected create error")
	}
	if !strings.Contains(err.Error(), "failed to create domain configuration") {
		t.Fatalf("expected configuration error, got %v", err)
	}
	if strings.Contains(err.Error(), "rollback failed") {
		t.Fatalf("expected successful rollback, got %v", err)
	}
	if atomic.LoadInt32(&deleteCalls) != 1 {
		t.Fatalf("expected 1 delete call, got %d", deleteCalls)
	}
	if atomic.LoadInt32(&getCalls) == 0 {
		t.Fatal("expected rollback to wait for domain deletion")
	}
	if d.Id() != "" {
		t.Fatalf("expected no resource ID after failed create, got %q", d.Id())
	}
}

func TestResourceDomainConfigCreateRollbackFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v2/domain":
			fmt.Fprint(w, `{"code":0}`)
		case r.Method == http.MethodPost && r.URL.Path == "/v2/domain/config":
			fmt.Fprint(w, `{"code":1001,"msg":"config failed"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/v2/domain":
			fmt.Fprint(w, `{"code":1002,"message":"delete failed"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := newCdnTestClient(t, server)
	d := cdnDomainConfigTestData(t, "rollback-failed.example.com")
	err := resourceDomainConfigCreate(d, client)
	if err == nil {
		t.Fatal("expected create error")
	}
	if !strings.Contains(err.Error(), "rollback failed") {
		t.Fatalf("expected rollback failure in error, got %v", err)
	}
	if !strings.Contains(err.Error(), "delete failed") {
		t.Fatalf("expected delete error in error, got %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("expected no resource ID after failed create, got %q", d.Id())
	}
}
