package utils

// SAR references: the tissue mass the SAR value is averaged over.
const (
	SarReference1g  = "1g"
	SarReference10g = "10g"
)

// Error messages of the SAR reference (400).
const (
	SarReferenceErrInvalid = "sar_reference must be \"1g\", \"10g\" or empty"
	SarReferenceErrNotSet  = "SAR reference is not set for this device. Set it in Devices."
)

// ValidateSarReference accepts "1g", "10g" and "". nil means not sent.
func ValidateSarReference(value *string) error {
	if value == nil {
		return nil
	}
	switch *value {
	case "", SarReference1g, SarReference10g:
		return nil
	}
	return NewValidationError(SarReferenceErrInvalid)
}

// SarReferenceSuffix is what follows the unit: " (over 10g)", or "" when the
// reference is not set.
func SarReferenceSuffix(reference string) string {
	if reference == "" {
		return ""
	}
	return " (over " + reference + ")"
}
