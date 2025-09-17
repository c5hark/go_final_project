package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

// isLeapYear проверяет високосный ли год
func isLeapYear(year int) bool {
	return year%4 == 0 && year%100 != 0 || year%400 == 0
}

// NextDate вычисляет следующую дату выполнения задачи на основе текущей даты, даты начала и правила повторения
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("repeat is empty")
	}

	start, err := time.ParseInLocation(dateFormat, dstart, time.UTC)
	if err != nil {
		return "", fmt.Errorf("dstart format error: %v", err)
	}
	now = now.UTC()

	parts := strings.Split(repeat, " ")
	if len(parts) == 0 {
		return "", fmt.Errorf("repeat is empty")
	}

	switch parts[0] {
	case "d":
		if len(parts) < 2 {
			return "", fmt.Errorf("d format error")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("interval format error: %v", err)
		}
		if interval <= 0 {
			return "", fmt.Errorf("interval format must be positive")
		}
		if interval > 400 {
			return "", fmt.Errorf("interval exceeds maximum of 400")
		}

		date := start
		date = date.AddDate(0, 0, interval)
		for !date.After(now) {
			date = date.AddDate(0, 0, interval)
		}
		return date.Format(dateFormat), nil

	case "w":
		if len(parts) < 2 {
			return "", fmt.Errorf("w format error: weekdays required")
		}
		var weekday [8]bool
		needValidWeekday := false
		dayStrs := strings.Split(parts[1], ",")
		for _, d := range dayStrs {
			day, err := strconv.Atoi(d)
			if err != nil || day < 1 || day > 7 {
				return "", fmt.Errorf("invalid weekday: %v", err)
			}
			weekday[day] = true
			needValidWeekday = true
		}
		if !needValidWeekday {
			return "", fmt.Errorf("no valid weekdays specified")
		}

		date := start
		date = date.AddDate(0, 0, 1)
		maxIterations := 3650
		for i := 0; i < maxIterations; i++ {
			if date.After(now) {
				wd := int(date.Weekday())
				if wd == 0 {
					wd = 7
				}
				if weekday[wd] {
					return date.Format(dateFormat), nil
				}
			}
			date = date.AddDate(0, 0, 1)
		}
		return "", fmt.Errorf("weekday found within %d days", maxIterations)

	case "m":
		if len(parts) < 2 {
			return "", fmt.Errorf("m format error: days required")
		}
		var day [32]bool
		var islastDay bool
		var ispenultimateDay bool

		for _, d := range strings.Split(parts[1], ",") {
			dayNum, err := strconv.Atoi(d)
			if err != nil || dayNum < -2 || dayNum == 0 || dayNum > 31 {
				return "", fmt.Errorf("invalid day of month: %v", err)
			}
			switch dayNum {
			case -1:
				islastDay = true
			case -2:
				ispenultimateDay = true
			default:
				day[dayNum] = true
			}
		}

		var month [13]bool
		for i := 1; i <= 12; i++ {
			month[i] = true
		}
		if len(parts) > 2 {
			for i := 1; i <= 12; i++ {
				month[i] = false
			}
			for _, m := range strings.Split(parts[2], ",") {
				monthNum, err := strconv.Atoi(m)
				if err != nil || monthNum < 1 || monthNum > 12 {
					return "", fmt.Errorf("invalid month: %v", err)
				}
				month[monthNum] = true
			}
		}

		date := start.AddDate(0, 0, 1)
		for i := 0; i < 3650; i++ {
			if date.After(now) && month[int(date.Month())] {
				dayNum := date.Day()

				firstOfNextMonth := time.Date(date.Year(), date.Month()+1, 1, 0, 0, 0, 0, date.Location())
				lastDayOfMonth := firstOfNextMonth.AddDate(0, 0, -1).Day()

				if day[dayNum] ||
					(islastDay && dayNum == lastDayOfMonth) ||
					(ispenultimateDay && dayNum == lastDayOfMonth-1) {
					return date.Format(dateFormat), nil
				}
			}
			date = date.AddDate(0, 0, 1)
		}
		return "", fmt.Errorf("day not found within 3650 days")

	case "y":
		date := start
		y, m, d := date.Date()

		next := time.Date(y+1, m, d, 0, 0, 0, 0, date.Location())
		if m == time.February && d == 29 && !isLeapYear(y+1) {
			next = time.Date(y+1, time.March, 1, 0, 0, 0, 0, date.Location())
		}
		date = next

		for date.Before(now) || date.Equal(now) {
			y, m, d := date.Date()
			next := time.Date(y+1, m, d, 0, 0, 0, 0, date.Location())

			if m == time.February && d == 29 && !isLeapYear(y+1) {
				next = time.Date(y+1, time.March, 1, 0, 0, 0, 0, date.Location())
			}
			date = next
		}

		y, m, d = date.Date()
		if m == time.February && d == 29 && !isLeapYear(y) {
			date = time.Date(y, time.March, 1, 0, 0, 0, 0, date.Location())
		}
		return date.Format(dateFormat), nil

	default:
		return "", fmt.Errorf("unsupported repeat format")
	}
}

// HandlerOfNextDate обрабатывает HTTP запрос /api/nextdate
func HandlerOfNextDate(w http.ResponseWriter, r *http.Request) {
	dstart := r.FormValue("date")
	nowStr := r.FormValue("now")
	repeatStr := r.FormValue("repeat")

	if dstart == "" || repeatStr == "" {
		http.Error(w, "date and repeat are required", http.StatusBadRequest)
		return
	}

	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.Parse(dateFormat, nowStr)
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid now format, expected 20060102: %v", err), http.StatusBadRequest)
			return
		}
	}
	nextDate, err := NextDate(now, dstart, repeatStr)
	if err != nil {
		http.Error(w, fmt.Sprintf("error calculating next date: %v", err), http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, nextDate)
}
