package validator

import (
	"slices"
	"testing"
)

func TestCheck(t *testing.T) {
	tests := []struct {
		name      string
		ok        bool
		wantValid bool
	}{
		{"passing check records nothing", true, true},
		{"failing check records an error", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New()
			v.Check(tt.ok, "email", "must be provided")

			if v.Valid() != tt.wantValid {
				t.Errorf("Valid() = %v, want %v", v.Valid(), tt.wantValid)
			}
			if !tt.wantValid {
				want := []Error{{Field: "email", Detail: "must be provided"}}
				if !slices.Equal(v.Errors, want) {
					t.Errorf("Errors = %+v, want %+v", v.Errors, want)
				}
			}
		})
	}
}

func TestErrorsKeepCheckOrderAndFirstPerField(t *testing.T) {
	v := New()
	v.Check(false, "email", "must be provided")
	v.Check(false, "password", "must be provided")
	v.Check(false, "email", "must be a valid address") // ignored: email already failed

	want := []Error{
		{Field: "email", Detail: "must be provided"},
		{Field: "password", Detail: "must be provided"},
	}
	if !slices.Equal(v.Errors, want) {
		t.Errorf("Errors = %+v, want %+v", v.Errors, want)
	}
}
