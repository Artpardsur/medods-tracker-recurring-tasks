package task

import (
	"time"
)

// NextOccurrence вычисляет следующую дату выполнения задачи после опорной даты
func (r *RecurrenceRule) NextOccurrence(after time.Time) *time.Time {
	if r == nil {
		return nil
	}

	switch r.Type {
	case "daily":
		next := after.AddDate(0, 0, r.Interval)
		return &next
	case "monthly":
		// Ищем ближайший подходящий день месяца
		year, month, _ := after.Date()
		for _, day := range r.MonthDays {
			candidate := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
			if candidate.After(after) {
				return &candidate
			}
		}
		// Если в текущем месяце не нашли, берем первый день следующего
		if len(r.MonthDays) > 0 {
			nextMonth := after.AddDate(0, 1, 0)
			next := time.Date(nextMonth.Year(), nextMonth.Month(), r.MonthDays[0], 0, 0, 0, 0, time.UTC)
			return &next
		}
	case "parity":
		for d := after.AddDate(0, 0, 1); ; d = d.AddDate(0, 0, 1) {
			day := d.Day()
			isEven := day%2 == 0
			if (r.Parity == "even" && isEven) || (r.Parity == "odd" && !isEven) {
				return &d
			}
		}
	case "specific_dates":
		for _, dateStr := range r.SpecificDates {
			parsed, _ := time.Parse("2006-01-02", dateStr)
			if parsed.After(after) {
				return &parsed
			}
		}
	}
	return nil
}

// HandleMonthEdgeCase обрабатывает граничные случаи (31 февраля -> 28/29 февраля)
func HandleMonthEdgeCase(year int, month time.Month, day int) time.Time {
	// Пытаемся создать дату
	t := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	// Если день был скорректирован (например 31 июня -> 1 июля), возвращаем последний день месяца
	if t.Day() != day {
		return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	}
	return t
}