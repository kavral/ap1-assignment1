package main //variant 14

import "fmt"

const MinYear, MaxYear = 1900, 2100

func main() {
	printDayOfYear(2026, 9, 1)
	printDayOfYear(2024, 12, 31)
	printDayOfYear(2026, 2, 29)

	printAddDays(2026, 12, 25, 10)
	printAddDays(2024, 2, 28, 1)
	printAddDays(2026, 1, 31, 365)
	printAddDays(2026, 1, 1, -1)

	printWeekday(2000, 1, 1)
	printWeekday(2026, 9, 1)
	printWeekday(2026, 12, 13)
	printWeekday(1899, 12, 31)

}

func IsLeap(y int) bool {
	return y%400 == 0 || (y%4 == 0 && y%100 != 0)
}

func DaysInMonth(y, m int) (int, error) {
	if y < MinYear || y > MaxYear {
		return 0, fmt.Errorf("year %d out of range %d-%d", y, MinYear, MaxYear)
	}

	switch m {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31, nil
	case 4, 6, 9, 11:
		return 30, nil
	case 2:
		if IsLeap(y) {
			return 29, nil
		}
		return 28, nil
	default:
		return 0, fmt.Errorf("month %d out of range 1-12", m)
	}
}

func validateDate(y, m, d int) error {
	if y < MinYear || y > MaxYear {
		return fmt.Errorf("year %d out of range %d-%d", y, MinYear, MaxYear)
	}

	days, err := DaysInMonth(y, m)
	if err != nil {
		return err
	}

	if d < 1 || d > days {
		return fmt.Errorf("invalid date %04d-%02d-%02d", y, m, d)
	}

	return nil
}

func DayOfYear(y, m, d int) (int, error) {
	if err := validateDate(y, m, d); err != nil {
		return 0, err
	}

	result := d

	for month := 1; month < m; month++ {
		days, _ := DaysInMonth(y, month)
		result += days
	}

	return result, nil
}

func AddDays(y, m, d, n int) (int, int, int, error) {
	if err := validateDate(y, m, d); err != nil {
		return 0, 0, 0, err
	}

	if n < 0 {
		return 0, 0, 0, fmt.Errorf("n must not be negative")
	}

	for n > 0 {
		d++
		days, _ := DaysInMonth(y, m)

		if d > days {
			d = 1
			m++

			if m > 12 {
				m = 1
				y++
			}
		}

		n--

		if y > MaxYear {
			return 0, 0, 0, fmt.Errorf(
				"year %d out of range %d-%d", y, MinYear, MaxYear)
		}
	}

	return y, m, d, nil
}

func Weekday(y, m, d int) (string, error) {
	if err := validateDate(y, m, d); err != nil {
		return "", err
	}

	weekdays := []string{
		"Monday", "Tuesday", "Wednesday", "Thursday",
		"Friday", "Saturday", "Sunday",
	}

	totalDays := 0

	for year := 1900; year < y; year++ {
		if IsLeap(year) {
			totalDays += 366
		} else {
			totalDays += 365
		}
	}

	dayOfYear, _ := DayOfYear(y, m, d)
	totalDays += dayOfYear - 1

	return weekdays[totalDays%7], nil
}

func printDayOfYear(y, m, d int) {
	result, err := DayOfYear(y, m, d)

	if err != nil {
		fmt.Printf("DayOfYear(%04d-%02d-%02d): %v\n", y, m, d, err)
	} else {
		fmt.Printf("DayOfYear(%04d-%02d-%02d) = %d\n", y, m, d, result)
	}
}

func printAddDays(y, m, d, n int) {
	newY, newM, newD, err := AddDays(y, m, d, n)

	if err != nil {
		fmt.Printf("AddDays(%04d-%02d-%02d, %d): %v\n", y, m, d, n, err)
	} else {
		fmt.Printf("AddDays(%04d-%02d-%02d, %d) = %04d-%02d-%02d\n",
			y, m, d, n, newY, newM, newD)
	}
}

func printWeekday(y, m, d int) {
	result, err := Weekday(y, m, d)

	if err != nil {
		fmt.Printf("Weekday(%04d-%02d-%02d): %v\n", y, m, d, err)
	} else {
		fmt.Printf("Weekday(%04d-%02d-%02d) = %s\n", y, m, d, result)
	}
}
