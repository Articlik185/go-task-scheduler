package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Articlik185/go-task-scheduler/pkg/db"
)

func afterNow(date, now time.Time) bool {
	return date.Format(db.DateFormat) > now.Format(db.DateFormat)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.Parse(db.DateFormat, dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("правило повторения не указано")
	}

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("неверный формат повторения")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil || interval < 1 || interval > 400 {
			return "", errors.New("неверный интервал дней")
		}
		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}

	case "y":
		if len(parts) != 1 {
			return "", errors.New("неверный формат годового повторения")
		}
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}

	case "w":
		if len(parts) != 2 {
			return "", errors.New("неверный формат недельного повторения")
		}
		var weekdays [8]bool

		for _, value := range strings.Split(parts[1], ",") {
			day, err := strconv.Atoi(value)
			if err != nil || day < 1 || day > 7 {
				return "", errors.New("неверный день недели")
			}
			weekdays[day] = true
		}

		if afterNow(now, date) {
			date = now
		}
		for {
			date = date.AddDate(0, 0, 1)
			weekday := int(date.Weekday())
			if weekday == 0 {
				weekday = 7
			}
			if weekdays[weekday] {
				break
			}
		}

	case "m":
		return nextMonthDate(date, now, parts)

	default:
		return "", errors.New("неизвестное правило повторения")
	}

	return date.Format(db.DateFormat), nil
}

// nextMonthDate ищет ближайшую подходящую дату по дням и месяцам.
// Значения -1 и -2 обозначают последний и предпоследний дни месяца.
func nextMonthDate(date, now time.Time, parts []string) (string, error) {
	if len(parts) < 2 || len(parts) > 3 {
		return "", errors.New("неверный формат месячного повторения")
	}

	var days [32]bool
	var months [13]bool
	var lastDay, prevDay bool

	for _, value := range strings.Split(parts[1], ",") {
		day, err := strconv.Atoi(value)
		if err != nil {
			return "", errors.New("неверный день месяца")
		}
		switch {
		case day == -1:
			lastDay = true
		case day == -2:
			prevDay = true
		case day >= 1 && day <= 31:
			days[day] = true
		default:
			return "", errors.New("неверный день месяца")
		}
	}

	if len(parts) == 3 {
		for _, value := range strings.Split(parts[2], ",") {
			month, err := strconv.Atoi(value)
			if err != nil || month < 1 || month > 12 {
				return "", errors.New("неверный месяц")
			}
			months[month] = true
		}
	} else {
		for i := 1; i <= 12; i++ {
			months[i] = true
		}
	}

	if afterNow(now, date) {
		date = now
	}

	// Между двумя 29 февраля может пройти восемь лет.
	limit := date.AddDate(8, 0, 0)

	for {
		date = date.AddDate(0, 0, 1)
		if date.After(limit) {
			return "", errors.New("невозможно определить следующую дату")
		}
		if !months[date.Month()] {
			continue
		}

		last := time.Date(date.Year(), date.Month()+1, 0,
			0, 0, 0, 0, date.Location()).Day()

		day := date.Day()
		if days[day] || (lastDay && day == last) ||
			(prevDay && day == last-1) {
			break
		}
	}

	return date.Format(db.DateFormat), nil
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	now := time.Now()
	if value := r.FormValue("now"); value != "" {
		var err error
		now, err = time.Parse(db.DateFormat, value)
		if err != nil {
			http.Error(w, "неверная дата", http.StatusBadRequest)
			return
		}
	}

	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	next, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, err := w.Write([]byte(next)); err != nil {
		log.Printf("запись даты: %v", err)
	}
}
