package domain

import "time"

// APIWeekdayFromTime преобразует дату в номер дня недели по контракту API: 1=Пн … 7=Вс.
// В стандартной библиотеке Go воскресенье = 0, поэтому делаем явное сопоставление.
func APIWeekdayFromTime(t time.Time) int {
	w := t.UTC().Weekday()
	if w == time.Sunday {
		return 7
	}
	return int(w) // Monday=1 … Saturday=6
}

// DayAllowed проверяет, входит ли день недели API (1–7) в список days из расписания.
func DayAllowed(days []int, apiDay int) bool {
	for _, d := range days {
		if d == apiDay {
			return true
		}
	}
	return false
}
