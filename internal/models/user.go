package models

import (
	"strings"
	"time"
)

type Date time.Time

const DateFormat = "2006-01-02"

// UnmarshalJSON parses YYYY-MM-DD strings into Date
func (d *Date) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "null" || s == "" {
		return nil
	}
	t, err := time.Parse(DateFormat, s)
	if err != nil {
		return err
	}
	*d = Date(t)
	return nil
}

// MarshalJSON formats Date to YYYY-MM-DD string
func (d Date) MarshalJSON() ([]byte, error) {
	t := time.Time(d)
	if t.IsZero() {
		return []byte("null"), nil
	}
	return []byte("\"" + t.Format(DateFormat) + "\""), nil
}

// Time converts Date back to time.Time
func (d Date) Time() time.Time {
	return time.Time(d)
}

// User represents the response structure for a user, containing the dynamically calculated age
type User struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Dob  Date   `json:"dob"`
	Age  *int   `json:"age,omitempty"` // Pointer so it can be omitted if not requested/calculated
}

// CreateUserRequest validates POST /users request
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
	Dob  Date   `json:"dob" validate:"required"`
}

// UpdateUserRequest validates PUT /users/:id request
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
	Dob  Date   `json:"dob" validate:"required"`
}

// CalculateAge calculates standard Gregorian age based on DOB and references it to the given current time
func CalculateAge(dob time.Time, now time.Time) int {
	age := now.Year() - dob.Year()
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}
	if age < 0 {
		return 0
	}
	return age
}
