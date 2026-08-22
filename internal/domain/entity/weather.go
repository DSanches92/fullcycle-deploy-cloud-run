package entity

import (
	"errors"
	"regexp"
)

var (
	ErrInvalidZipcode  = errors.New("invalid zipcode")
	ErrZipcodeNotFound = errors.New("can not find zipcode")
)

type Zipcode string

var zipcodeRegex = regexp.MustCompile(`^\d{8}$`)

func (z Zipcode) Validate() error {
	if !zipcodeRegex.MatchString(string(z)) {
		return ErrInvalidZipcode
	}
	return nil
}

type Weather struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}
