package policy

import "time"

func IsWithinBusinessHours(startHour, endHour int) bool {
	now := time.Now()
	hour := now.Hour()

	return hour >= startHour && hour < endHour
}