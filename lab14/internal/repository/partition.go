package repository

import (
	"fmt"
	"time"
)

// Partition is one month of sensor_readings. From is included, To is not.
type Partition struct {
	Name     string
	From, To time.Time
}

// MonthPartition describes the partition offset months after the month of t.
// It counts from the first day of the month: on 31 January,
// t.AddDate(0, 1, 0) is a day in March, and February would be skipped.
func MonthPartition(t time.Time, offset int) Partition {
	year, month, _ := t.UTC().Date()
	from := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC).AddDate(0, offset, 0)
	return Partition{
		Name: fmt.Sprintf("sensor_readings_y%dm%02d", from.Year(), from.Month()),
		From: from,
		To:   from.AddDate(0, 1, 0),
	}
}
