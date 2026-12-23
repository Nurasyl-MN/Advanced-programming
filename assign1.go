package main

import (
	"fmt"
	"time"
)

const CalWidth = 21

func PrintCalendar(year int, month time.Month, mark int) {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	days := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	offset := (int(first.Weekday()) + 6) % 7
	title := fmt.Sprintf("%s %d", month, year)
	padding := (CalWidth - len(title)) / 2
	fmt.Printf("%*s%s\n", padding, "", title)
	fmt.Println("Mo Tu We Th Fr Sa Su")
	for i := 0; i < offset; i++ {
		fmt.Print("   ")
	}
	for day := 1; day <= days; day++ {
		if day == mark {
			fmt.Printf("%3s", fmt.Sprintf("*%d", day))
		} else {
			fmt.Printf("%3d", day)
		}
		if (offset+day)%7 == 0 {
			fmt.Println()
		}
	}
	if (offset+days)%7 != 0 {
		fmt.Println()
	}
}
func CountDays(year int, month time.Month) (workdays, weekend int) {
	days := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()

	for day := 1; day <= days; day++ {
		date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		switch date.Weekday() {
		case time.Saturday, time.Sunday:
			weekend++
		default:
			workdays++
		}
	}
	return workdays, weekend
}
func main() {
	PrintCalendar(2026, time.September, 15)
	fmt.Println()
	PrintCalendar(2026, time.November, 0)
	fmt.Println()
	PrintCalendar(2027, time.February, 0)
	fmt.Println()
	w, e := CountDays(2026, time.September)
	fmt.Printf("September 2026: %d workdays, %d weekend days\n", w, e)
	w, e = CountDays(2027, time.February)
	fmt.Printf("February 2027: %d workdays, %d weekend days\n", w, e)
}
