package schema

import (
	"testing"
)

func TestValidate_ValidDocument(t *testing.T) {
	body := []byte(`{"basics": {"name": "Jane Doe", "email": "jane@example.com"}}`)
	valid, errs, err := Validate(body)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !valid {
		t.Errorf("expected valid=true, got false; errors: %v", errs)
	}
	if len(errs) != 0 {
		t.Errorf("expected no errors, got %v", errs)
	}
}

func TestValidate_SchemaInvalidDocument(t *testing.T) {
	body := []byte(`{"basics": {"email": 12345}}`)
	valid, errs, err := Validate(body)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if valid {
		t.Error("expected valid=false, got true")
	}
	if len(errs) == 0 {
		t.Error("expected non-empty errors, got none")
	}
}

func TestValidate_MalformedJSON(t *testing.T) {
	body := []byte(`{not valid json`)
	valid, errs, err := Validate(body)
	if err == nil {
		t.Error("expected non-nil error for malformed JSON")
	}
	if valid {
		t.Error("expected valid=false for malformed JSON")
	}
	if len(errs) != 0 {
		t.Errorf("expected no validation errors for malformed JSON, got %v", errs)
	}
}

func TestValidate_EmptyBody(t *testing.T) {
	valid, errs, err := Validate(nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !valid {
		t.Errorf("expected valid=true for empty body, got false; errors: %v", errs)
	}
	if len(errs) != 0 {
		t.Errorf("expected no errors for empty body, got %v", errs)
	}
}

func TestValidate_EmptyByteSlice(t *testing.T) {
	valid, errs, err := Validate([]byte{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !valid {
		t.Errorf("expected valid=true for empty byte slice, got false; errors: %v", errs)
	}
	if len(errs) != 0 {
		t.Errorf("expected no errors for empty byte slice, got %v", errs)
	}
}
