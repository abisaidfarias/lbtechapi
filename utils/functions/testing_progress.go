package functions

import "github.com/abisaidfarias/lbtechapi/utils"

// TestingProgressAuto, sent as testing_progress, clears the manual value so the
// front goes back to the automatic % (Cambios 11-Dic, point 2).
const TestingProgressAuto = -1

// ErrTestingProgressRange is shown to the user as is.
const ErrTestingProgressRange = "the Testing progress must be between 0 and 100"

// ValidateTestingProgress accepts nil (not sent: keep the stored value),
// TestingProgressAuto (clear it) or a manual 0..100 %.
func ValidateTestingProgress(progress *int) error {
	if progress == nil || *progress == TestingProgressAuto {
		return nil
	}
	if *progress < 0 || *progress > 100 {
		return utils.NewValidationError(ErrTestingProgressRange)
	}
	return nil
}
