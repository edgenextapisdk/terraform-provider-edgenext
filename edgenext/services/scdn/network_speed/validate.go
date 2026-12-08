package networkspeed

import "fmt"

// validateNetworkSpeedBusinessFields validates the required business identity
// fields of a new network speed config resource.
//
// business_id and business_type are Optional+Computed. When their values come
// from another resource that is not created yet (for example
// business_id = rule_template.id), Terraform reports them as "known after
// apply" during plan. In that case NewValueKnown is false and validation is
// deferred to apply time, when the real value is available.
func validateNetworkSpeedBusinessFields(
	idKnown bool, id int, idOK bool,
	typeKnown bool, bizType string, typeOK bool,
) error {
	if !idKnown {
		return nil
	}
	if !idOK || id == 0 {
		return fmt.Errorf("business_id is required for new resources")
	}

	if !typeKnown {
		return nil
	}
	if !typeOK || bizType == "" {
		return fmt.Errorf("business_type is required for new resources")
	}

	return nil
}
