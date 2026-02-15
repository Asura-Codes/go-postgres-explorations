package repository

import (
	"testing"
	"time"
)

func TestMonthPartitionAtTheEndOfAMonth(t *testing.T) {
	tests := []struct {
		day    string
		offset int
		want   string
	}{
		{"2027-01-31", 0, "sensor_readings_y2027m01"},
		{"2027-01-31", 1, "sensor_readings_y2027m02"},
		{"2027-12-31", 1, "sensor_readings_y2028m01"},
	}
	for _, test := range tests {
		day, err := time.Parse(time.DateOnly, test.day)
		if err != nil {
			t.Fatal(err)
		}
		if got := MonthPartition(day, test.offset).Name; got != test.want {
			t.Errorf("%s + %d months: got %s, want %s", test.day, test.offset, got, test.want)
		}
	}
}
