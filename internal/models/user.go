package models

import (
	"database/sql/driver"
	"fmt"
	"time"
)

type User struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	Firstname  string `json:"firstname"`
	Lastname   string `json:"lastname"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Sex        string `json:"sex"`        // "Male", "Female", หรือ "Other"
	BirthDate  Date   `json:"birth_date"` // ใช้ custom type
	Occupation string `json:"occupation"`
	Profile    string `json:"profile"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Custom date type to parse "YYYY-MM-DD"
type Date struct {
	time.Time
}

const dateLayout = "2006-01-02"

// JSON unmarshal
func (d *Date) UnmarshalJSON(b []byte) error {
	s := string(b)
	if len(s) >= 2 {
		s = s[1 : len(s)-1] // remove quotes
	}
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return err
	}
	d.Time = t
	return nil
}

// JSON marshal
func (d Date) MarshalJSON() ([]byte, error) {
	return []byte(`"` + d.Time.Format(dateLayout) + `"`), nil
}

// Scan implements sql.Scanner interface (for reading from DB)
func (d *Date) Scan(value interface{}) error {
	if value == nil {
		d.Time = time.Time{}
		return nil
	}
	switch v := value.(type) {
	case time.Time:
		d.Time = v
		return nil
	case []byte:
		t, err := time.Parse(dateLayout, string(v))
		if err != nil {
			return err
		}
		d.Time = t
		return nil
	case string:
		t, err := time.Parse(dateLayout, v)
		if err != nil {
			return err
		}
		d.Time = t
		return nil
	default:
		return fmt.Errorf("cannot scan type %T into Date", value)
	}
}

// Value implements driver.Valuer interface (for writing to DB)
func (d Date) Value() (driver.Value, error) {
	if d.IsZero() {
		return nil, nil
	}
	return d.Time.Format(dateLayout), nil
}
