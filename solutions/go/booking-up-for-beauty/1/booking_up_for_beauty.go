package booking

import (
	"fmt"
	"time"
)

const (
	scheduleLayout          = "1/2/2006 15:04:05"
	hasPassedLayout         = "January 2, 2006 15:04:05"
	afternoonLayout           = "Monday, January 2, 2006 15:04:05"
	descriptionOutputLayout = "Monday, January 2, 2006, at 15:04"
)

func parseDate(layout, date string) time.Time {
	t, err := time.Parse(layout, date)
	if err != nil {
		fmt.Println("Erro ao fazer parse:", err)
	}
	return t
}

func Schedule(date string) time.Time {
	return parseDate(scheduleLayout, date)
}

func HasPassed(date string) bool {
	t := parseDate(hasPassedLayout, date)
	return time.Now().After(t)
}

func IsAfternoonAppointment(date string) bool {
	t := parseDate(afternoonLayout, date)
	hour := t.Hour()
	return hour >= 12 && hour < 18
}

func Description(date string) string {
	t := parseDate(scheduleLayout, date)
	return fmt.Sprintf("You have an appointment on %s.", t.Format(descriptionOutputLayout))
}

// AnniversaryDate returns a Time with this year's anniversary.
func AnniversaryDate() time.Time {
	return time.Date(time.Now().Year(), time.September, 15, 0, 0, 0, 0, time.UTC)
}

