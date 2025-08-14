package utils

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// NextDate вычисляет следующую дату выполнения задачи
func NextDate(now time.Time, date string, repeat string) (string, error) {
	// Парсим исходную дату
	startDate, err := time.Parse("20060102", date)
	if err != nil {
		return "", err
	}

	// Если нет правила повторения, возвращаем пустую строку
	if repeat == "" {
		return "", nil
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("empty repeat rule")
	}

	ruleType := parts[0]

	switch ruleType {
	case "y":
		// Ежегодно
		return nextYearly(now, startDate)
	case "d":
		// Через N дней
		if len(parts) < 2 {
			return "", fmt.Errorf("daily rule requires days interval")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days <= 0 || days > 400 {
			return "", fmt.Errorf("invalid days interval: %s", parts[1])
		}
		return nextDaily(now, startDate, days)
	case "w":
		// По дням недели - без дополнительных параметров возвращаем ошибку
		if len(parts) < 2 {
			return "", fmt.Errorf("weekly rule requires days")
		}
		return nextWeekly(now, startDate, parts[1])
	case "m":
		// По дням месяца
		if len(parts) < 2 {
			return "", fmt.Errorf("monthly rule requires days")
		}
		return nextMonthly(now, startDate, parts[1:])
	default:
		// Неизвестное правило - возвращаем ошибку
		return "", fmt.Errorf("unknown repeat rule: %s", ruleType)
	}
}

func nextYearly(now time.Time, startDate time.Time) (string, error) {
	// Для годового повторения ищем следующий год после startDate
	// Если startDate после now, то следующая дата = startDate + 1 год
	// Если startDate до или равна now, то следующая дата = ближайший год после now

	nextYear := startDate.Year()
	if startDate.After(now) {
		// Если startDate в будущем относительно now, добавляем год к startDate
		nextYear = startDate.Year() + 1
	} else {
		// Если startDate в прошлом или настоящем, ищем ближайший год после now
		nextYear = now.Year()
		thisYearDate := time.Date(now.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, now.Location())
		if thisYearDate.Before(now) || thisYearDate.Equal(now) {
			nextYear = now.Year() + 1
		}
	}

	// Обрабатываем 29 февраля
	if startDate.Month() == 2 && startDate.Day() == 29 {
		if !isLeapYear(nextYear) {
			// Если не високосный год, переносим на 1 марта
			return time.Date(nextYear, 3, 1, 0, 0, 0, 0, now.Location()).Format("20060102"), nil
		}
	}

	return time.Date(nextYear, startDate.Month(), startDate.Day(), 0, 0, 0, 0, now.Location()).Format("20060102"), nil
}

func nextDaily(now time.Time, startDate time.Time, days int) (string, error) {
	// Находим следующую дату больше now
	currentDate := startDate

	// Если startDate уже после now, берем следующий интервал
	if currentDate.After(now) {
		currentDate = currentDate.AddDate(0, 0, days)
	} else {
		// Если startDate до или равна now, ищем ближайшую дату после now
		for currentDate.Before(now) || currentDate.Equal(now) {
			currentDate = currentDate.AddDate(0, 0, days)
		}
	}

	return currentDate.Format("20060102"), nil
}

func nextWeekly(now time.Time, startDate time.Time, weekDaysStr string) (string, error) {
	weekDays := strings.Split(weekDaysStr, ",")
	var days []int

	for _, dayStr := range weekDays {
		day, err := strconv.Atoi(strings.TrimSpace(dayStr))
		if err != nil || day < 1 || day > 7 {
			return "", fmt.Errorf("invalid weekday: %s", dayStr)
		}
		days = append(days, day)
	}

	if len(days) == 0 {
		return "", fmt.Errorf("no valid weekdays specified")
	}

	// Ищем ближайший день недели начиная с завтрашнего дня
	current := now.AddDate(0, 0, 1)
	for i := 0; i < 14; i++ { // Максимум 2 недели
		weekday := int(current.Weekday())
		if weekday == 0 {
			weekday = 7 // Воскресенье = 7
		}

		for _, day := range days {
			if weekday == day {
				return current.Format("20060102"), nil
			}
		}
		current = current.AddDate(0, 0, 1)
	}

	return "", fmt.Errorf("no suitable weekday found")
}

func nextMonthly(now time.Time, startDate time.Time, parts []string) (string, error) {
	if len(parts) == 0 {
		return "", fmt.Errorf("monthly rule requires parameters")
	}

	// Парсим дни месяца
	var monthDays []int
	var months []int

	// Первая часть - дни месяца
	dayParts := strings.Split(parts[0], ",")
	for _, dayStr := range dayParts {
		day, err := strconv.Atoi(strings.TrimSpace(dayStr))
		if err != nil {
			return "", fmt.Errorf("invalid month day: %s", dayStr)
		}
		monthDays = append(monthDays, day)
	}

	// Вторая часть (если есть) - месяцы
	if len(parts) > 1 {
		monthParts := strings.Split(parts[1], ",")
		for _, monthStr := range monthParts {
			month, err := strconv.Atoi(strings.TrimSpace(monthStr))
			if err != nil || month < 1 || month > 12 {
				return "", fmt.Errorf("invalid month: %s", monthStr)
			}
			months = append(months, month)
		}
	}

	// Если месяцы не указаны, используем все месяцы
	if len(months) == 0 {
		for i := 1; i <= 12; i++ {
			months = append(months, i)
		}
	}

	// Ищем ближайшую дату
	current := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	for i := 0; i < 24; i++ { // Максимум 2 года
		for _, month := range months {
			for _, day := range monthDays {
				var candidateDate time.Time

				if day < 0 {
					// Отрицательный день - с конца месяца
					lastDay := daysInMonth(current.Year(), time.Month(month))
					actualDay := lastDay + day + 1
					if actualDay > 0 {
						candidateDate = time.Date(current.Year(), time.Month(month), actualDay, 0, 0, 0, 0, now.Location())
					} else {
						continue
					}
				} else {
					// Обычный день месяца
					if day > daysInMonth(current.Year(), time.Month(month)) {
						continue
					}
					candidateDate = time.Date(current.Year(), time.Month(month), day, 0, 0, 0, 0, now.Location())
				}

				if candidateDate.After(now) {
					return candidateDate.Format("20060102"), nil
				}
			}
		}
		current = current.AddDate(1, 0, 0)
	}

	return "", fmt.Errorf("no suitable monthly date found")
}

func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
