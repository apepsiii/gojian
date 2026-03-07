package validation

import "testing"

func TestRequiredReturnsErrorsForBlankFields(t *testing.T) {
	errs := Required(map[string]string{
		"username": "",
		"password": "secret",
		"role":     "   ",
	})

	if len(errs) != 2 {
		t.Fatalf("expected 2 validation errors, got %d", len(errs))
	}
}