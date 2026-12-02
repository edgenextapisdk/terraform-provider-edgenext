package cdn

import (
	"strings"
	"testing"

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
