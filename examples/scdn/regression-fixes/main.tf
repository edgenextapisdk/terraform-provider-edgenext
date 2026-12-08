# Example: Regression Fixes Verification
# This example reproduces and verifies two provider lifecycle fixes:
#   1. WAF/DDoS config destroy must not block security protection template
#      deletion. WAF/DDoS settings are built-in properties of the template, not
#      independently deletable resources. Their Delete now tolerates reset
#      failures such as "1011000 Database Operation Failed".
#   2. network_speed_config.business_id can reference a rule_template ID that is
#      "known after apply". CustomizeDiff no longer rejects the unknown value
#      during plan.
#
# Apply once to create all resources, then destroy to verify both fixes:
#   terraform apply
#   terraform destroy
# A clean destroy (no "1011000" error, no manual `terraform state rm` needed)
# verifies fix 1; a clean plan/apply with business_id = rule_template.id
# verifies fix 2.

terraform {
  required_providers {
    edgenext = {
      source  = "edgenextapisdk/edgenext"
      version = "~> 1.0"
    }
  }
}

provider "edgenext" {
  access_key = var.access_key
  secret_key = var.secret_key
  endpoint   = var.endpoint
}

variable "access_key" {
  description = "EdgeNext Access Key"
  type        = string
  sensitive   = true
}

variable "secret_key" {
  description = "EdgeNext Secret Key"
  type        = string
  sensitive   = true
}

variable "endpoint" {
  description = "EdgeNext SCDN API Endpoint"
  type        = string
  default     = "https://api.edgenextscdn.com"
}

# ---------------------------------------------------------------------------
# Fix 1: security protection template + WAF/DDoS config destroy tolerance
# ---------------------------------------------------------------------------
resource "edgenext_scdn_security_protection_template" "example" {
  name   = "tf-regression-security-protection"
  remark = "Regression test for WAF/DDoS destroy tolerance"
}

resource "edgenext_scdn_security_protection_waf_config" "example" {
  business_id = edgenext_scdn_security_protection_template.example.business_id

  waf_rule_config {
    status    = "on"
    ai_status = "off"
    waf_level = "general"
    waf_mode  = "observe"
  }
}

resource "edgenext_scdn_security_protection_ddos_config" "example" {
  business_id = edgenext_scdn_security_protection_template.example.business_id

  application_ddos_protection {
    status                = "on"
    ai_cc_status          = "off"
    type                  = "general"
    need_attack_detection = 0
  }
}

# ---------------------------------------------------------------------------
# Fix 2: network_speed_config with business_id known after apply
# ---------------------------------------------------------------------------
resource "edgenext_scdn_rule_template" "example" {
  name        = "tf-regression-network-speed"
  description = "Regression test for unknown business_id"
  app_type    = "network_speed"
}

resource "edgenext_scdn_network_speed_config" "example" {
  # business_id references a template created in the same apply, so it is
  # "known after apply" during plan. This is exactly the fix-2 scenario.
  business_id   = edgenext_scdn_rule_template.example.id
  business_type = "tpl"
}

output "security_template_business_id" {
  description = "Business ID of the security protection template"
  value       = edgenext_scdn_security_protection_template.example.business_id
}

output "network_speed_template_id" {
  description = "ID of the rule template used as network_speed_config.business_id"
  value       = edgenext_scdn_rule_template.example.id
}
