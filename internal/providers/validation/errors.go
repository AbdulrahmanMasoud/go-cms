package validation

func ErrorMessages() map[string]string {
	return map[string]string{
		"required": "The filed is required",
		"email":    "The field must a vailed email",
		"min":      "Should be more than the limit",
		"max":      "Should be less the limit",
	}
}
