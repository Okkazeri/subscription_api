package models

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          uuid.UUID   `db:"id" json:"id"`
	ServiceName string      `db:"service_name" json:"service_name"`
	Price       int         `db:"price" json:"price"`
	UserID      uuid.UUID   `db:"user_id" json:"user_id"`
	StartDate   CustomTime  `db:"start_date" json:"start_date"`
	EndDate     *CustomTime `db:"end_date,omitempty" json:"end_date,omitempty"`
}

type SubscriptionFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
	StartDate   *time.Time
	EndDate     *time.Time
}

type CustomTime time.Time

func (ct *CustomTime) UnmarshalJSON(b []byte) error {
	str := strings.Trim(string(b), "\"")
	t, err := time.Parse("01-2006", str)
	if err != nil {
		return err
	}
	*ct = CustomTime(t)
	return nil
}

func (ct CustomTime) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf("\"%s\"", time.Time(ct).Format("01-2006"))), nil
}

func (ct CustomTime) Value() (driver.Value, error) {
	return time.Time(ct), nil
}

func (ct *CustomTime) Scan(src interface{}) error {
	if src == nil {
		*ct = CustomTime(time.Time{})
		return nil
	}
	if t, ok := src.(time.Time); ok {
		*ct = CustomTime(t)
		return nil
	}
	return fmt.Errorf("cannot scan %T into CustomTime", src)
}

func (ct CustomTime) IsZero() bool {
	return time.Time(ct).IsZero()
}
