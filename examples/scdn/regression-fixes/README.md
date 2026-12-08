# Regression Fixes Verification

This example reproduces and verifies two provider lifecycle fixes.

## Scenarios

### 1. WAF/DDoS config destroy tolerance

On this platform, WAF and DDoS settings are built-in properties of a security
protection template, not independently deletable resources. During `terraform
destroy`, the provider resets these configs. Older versions failed with
`1011000 Database Operation Failed` when the configs had already been cleaned
up with the template, blocking template deletion and requiring a manual
`terraform state rm`. The fix tolerates these reset errors so the whole template
can be destroyed.

Resources: `edgenext_scdn_security_protection_template`,
`edgenext_scdn_security_protection_waf_config`,
`edgenext_scdn_security_protection_ddos_config`.

### 2. `business_id` known after apply

`network_speed_config.business_id` references the ID of a `rule_template`
created in the same apply. During `terraform plan` that ID is `known after
apply`. Older versions treated the unknown value as missing and failed with
`business_id is required for new resources`. The fix defers validation of
unknown values to apply time.

Resources: `edgenext_scdn_rule_template`, `edgenext_scdn_network_speed_config`.

## Usage

1. Copy `terraform.tfvars.example` to `terraform.tfvars` and fill in your credentials:

```bash
cp terraform.tfvars.example terraform.tfvars
```

2. Initialize and apply:

```bash
terraform init
terraform plan   # verifies scenario 2: no "business_id is required" error
terraform apply
```

3. Destroy to verify scenario 1:

```bash
terraform destroy   # no "1011000" error, no manual state cleanup needed
```

## Outputs

- `security_template_business_id`: business ID of the security protection template
- `network_speed_template_id`: ID of the rule template used as `business_id`
