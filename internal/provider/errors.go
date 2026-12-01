package provider

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"

	"github.com/TeamEyesoft/terraform-provider-ionosdev/internal/ionosdns"
)

// getIndentedBody returns the body of an API error, indented when it is a JSON array.
func getIndentedBody(err error) string {
	var apiErr *ionosdns.APIError
	if errors.As(err, &apiErr) {
		var unmarshalled []interface{}
		if json.Unmarshal(apiErr.Body, &unmarshalled) == nil {
			if body, jsonErr := json.MarshalIndent(unmarshalled, "", "    "); jsonErr == nil {
				return string(body)
			}
		}
		return string(apiErr.Body)
	}
	// Not an API error (e.g. network error)
	return err.Error()
}

func appendError(diags diag.Diagnostics, summary string, err error) diag.Diagnostics {
	return append(diags, diag.Diagnostic{
		Severity: diag.Error,
		Summary:  summary,
		Detail:   fmt.Sprintf("%v\n", getIndentedBody(err)),
	})
}
