package entity

import (
	"errors"
	"testing"
)

func TestZipcode_Validate(t *testing.T) {
	tests := []struct {
		name    string
		zipcode Zipcode
		wantErr error
	}{
		{"valid zipcode", "01001000", nil},
		{"valid zipcode all zeros format", "99999999", nil},
		{"too short", "1234", ErrInvalidZipcode},
		{"too long", "010010000", ErrInvalidZipcode},
		{"with letters", "1234567A", ErrInvalidZipcode},
		{"all letters", "abcdefgh", ErrInvalidZipcode},
		{"empty", "", ErrInvalidZipcode},
		{"special chars", "12345-67", ErrInvalidZipcode},
		{"spaces", "01001 00", ErrInvalidZipcode},
		{"with dash full", "01001-000", ErrInvalidZipcode},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.zipcode.Validate()

			if !errors.Is(err, tt.wantErr) && err != tt.wantErr {
				t.Errorf("Validate(%q) = %v, want %v", tt.zipcode, err, tt.wantErr)
			}
		})
	}
}
