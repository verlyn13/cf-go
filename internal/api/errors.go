package api

import (
    "errors"
    "encoding/json"
    "fmt"
    "strings"
)

// Common Cloudflare API error codes
const (
	ErrCodeSuccess           = 10000 // Not actually an error, but appears in messages
	ErrCodeAuthentication    = 10000 // When in errors array, it means auth failed
	ErrCodeUnauthorized      = 9103
	ErrCodeForbidden         = 9106
	ErrCodeIPRestriction     = 9109
	ErrCodeInvalidToken      = 6003
	ErrCodeTokenNotActive    = 6111
	ErrCodeRateLimited       = 10001
	ErrCodeResourceNotFound  = 7003
	ErrCodeZoneNotFound      = 1001
	ErrCodeDNSValidation     = 1004
	ErrCodeDNSRecordNotFound = 1001
	ErrCodeInvalidRequest    = 6007
	ErrCodeMissingPermission = 9000
)

// ErrorDetails provides detailed error information
type ErrorDetails struct {
	Code       int               `json:"code"`
	Message    string            `json:"message"`
	Suggestion string            `json:"suggestion,omitempty"`
	Context    map[string]string `json:"context,omitempty"`
}

// ParseAPIError creates a detailed error from a Cloudflare API error
func ParseAPIError(err ResponseError, endpoint string, method string) error {
	details := ErrorDetails{
		Code:    err.Code,
		Message: err.Message,
		Context: map[string]string{
			"endpoint": endpoint,
			"method":   method,
		},
	}

	// Add specific suggestions based on error code
	switch err.Code {
	case ErrCodeIPRestriction:
		ip, _ := GetPublicIP()
		details.Context["current_ip"] = ip
		details.Suggestion = fmt.Sprintf(
			"Your IP (%s) is not authorized for this token.\n"+
				"Options:\n"+
				"  1. Add your IP to the token: https://dash.cloudflare.com/profile/api-tokens\n"+
				"  2. Create a new token without IP restrictions\n"+
				"  3. Use a VPN to connect from an authorized IP",
			ip)

	case ErrCodeAuthentication:
		if strings.Contains(endpoint, "zones/") && !strings.Contains(endpoint, "zones?") {
			// Likely a zone mismatch
			details.Suggestion = "This token may not have access to this specific zone.\n" +
				"Check that the zone ID matches a zone this token can access.\n" +
				"Run 'cf diag token' to see accessible zones."
		} else {
			details.Suggestion = "Token authentication failed.\n" +
				"Verify the token is valid with: cf diag token"
		}

	case ErrCodeUnauthorized:
		details.Suggestion = "Token is missing required permissions for this operation.\n" +
			"Check token permissions at: https://dash.cloudflare.com/profile/api-tokens"

	case ErrCodeForbidden:
		details.Suggestion = "Access forbidden. This operation may require a different token scope."

	case ErrCodeRateLimited:
		details.Suggestion = "Rate limit exceeded. Wait a moment before retrying."

	case ErrCodeResourceNotFound, ErrCodeZoneNotFound:
		details.Suggestion = "Resource not found. Verify the ID is correct."

	case ErrCodeDNSValidation:
		details.Suggestion = "DNS record validation failed. Check the record format and values."

	case ErrCodeInvalidToken:
		details.Suggestion = "Token is invalid. It may have been revoked or corrupted.\n" +
			"Create a new token at: https://dash.cloudflare.com/profile/api-tokens"

	case ErrCodeTokenNotActive:
		details.Suggestion = "Token is not active. It may be paused or expired.\n" +
			"Check token status at: https://dash.cloudflare.com/profile/api-tokens"

	case ErrCodeMissingPermission:
		details.Suggestion = "Token lacks necessary permissions for this operation.\n" +
			"Review and update token permissions."

	default:
		if err.Code >= 6000 && err.Code < 7000 {
			details.Suggestion = "Token-related error. Check token configuration."
		} else if err.Code >= 9000 && err.Code < 10000 {
			details.Suggestion = "Authorization error. Check token permissions and restrictions."
		}
	}

	return formatDetailedError(details)
}

// formatDetailedError creates a formatted error message
func formatDetailedError(details ErrorDetails) error {
	var sb strings.Builder

	// Main error
	sb.WriteString(fmt.Sprintf("API Error %d: %s\n", details.Code, details.Message))

	// Context
	if len(details.Context) > 0 {
		sb.WriteString("\nContext:\n")
		for k, v := range details.Context {
			sb.WriteString(fmt.Sprintf("  %s: %s\n", k, v))
		}
	}

	// Suggestion
	if details.Suggestion != "" {
		sb.WriteString("\n")
		sb.WriteString(details.Suggestion)
	}

    return errors.New(sb.String())
}

// DiagnoseToken provides detailed token diagnostics
func DiagnoseToken(client *Client) (*TokenDiagnostics, error) {
	diag := &TokenDiagnostics{
		Valid: false,
	}

	// Get current IP
	ip, err := GetPublicIP()
	if err == nil {
		diag.CurrentIP = ip
	}

	// Test token verification
	resp, err := client.request("GET", "user/tokens/verify", nil)
	if err != nil {
		if apiErr, ok := err.(*APIError); ok {
			diag.Error = apiErr.Message
			diag.ErrorCode = apiErr.Code
		} else {
			diag.Error = err.Error()
		}
		return diag, nil
	}

	// Parse verification response
	var verifyResult struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(resp.Result, &verifyResult); err == nil {
		diag.Valid = true
		diag.TokenID = verifyResult.ID
		diag.Status = verifyResult.Status
	}

	// Try to list zones
	zonesResp, err := client.request("GET", "zones?per_page=5", nil)
	if err != nil {
		if strings.Contains(err.Error(), "9109") {
			diag.IPRestricted = true
		}
		diag.ZonesError = err.Error()
	} else {
		var zones []Zone
		if err := json.Unmarshal(zonesResp.Result, &zones); err == nil {
			diag.AccessibleZones = make([]string, len(zones))
			for i, z := range zones {
				diag.AccessibleZones[i] = fmt.Sprintf("%s (%s)", z.Name, z.ID)
			}
		}
	}

	return diag, nil
}

// TokenDiagnostics contains token diagnostic information
type TokenDiagnostics struct {
	Valid           bool     `json:"valid"`
	TokenID         string   `json:"token_id,omitempty"`
	Status          string   `json:"status,omitempty"`
	CurrentIP       string   `json:"current_ip,omitempty"`
	IPRestricted    bool     `json:"ip_restricted"`
	AccessibleZones []string `json:"accessible_zones,omitempty"`
	Error           string   `json:"error,omitempty"`
	ErrorCode       int      `json:"error_code,omitempty"`
	ZonesError      string   `json:"zones_error,omitempty"`
}

// APIError is a structured API error
type APIError struct {
	Code       int
	Message    string
	Endpoint   string
	Method     string
	Suggestion string
}

func (e *APIError) Error() string {
	if e.Suggestion != "" {
		return fmt.Sprintf("%s\n%s", e.Message, e.Suggestion)
	}
	return e.Message
}
