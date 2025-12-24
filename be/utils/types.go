package utils

import (
	"time"
)

type DateTime struct {
	time.Time
}

func (t *DateTime) UnmarshalJSON(data []byte) error {
	str := string(data[1 : len(data)-1])

	parsedTime, err := time.Parse("2006-01-02", str)
	if err != nil {
		return err
	}

	t.Time = parsedTime
	return nil
}

type ClockTime struct {
	time.Time
}

func (t *ClockTime) UnmarshalJSON(data []byte) error {
	str := string(data[1 : len(data)-1])

	parsedTime, err := time.Parse("15:04:05", str)
	if err != nil {
		return err
	}

	t.Time = parsedTime
	return nil
}
