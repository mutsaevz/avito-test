package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// NamespaceSlotUUID — фиксированный namespace для UUID v5 слотов (стабильные идентификаторы).
// Любой постоянный UUID подходит; главное — не менять его между релизами.
var NamespaceSlotUUID = uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")

// SlotIDFor вычисляет детерминированный UUID слота по переговорке и моменту начала (UTC).
// Один и тот же интервал всегда получает один и тот же id — это удовлетворяет требованию ТЗ
// о стабильных UUID без предварительной генерации всех слотов на годы вперёд.
func SlotIDFor(roomID uuid.UUID, startUTC time.Time) uuid.UUID {
	name := fmt.Sprintf("%s|%s", roomID.String(), startUTC.UTC().Format(time.RFC3339))
	return uuid.NewSHA1(NamespaceSlotUUID, []byte(name))
}

// ParseHHMM парсит строку "HH:MM" как время суток в UTC для указанной календарной даты.
func ParseHHMM(dayUTC time.Time, hhmm string) (time.Time, error) {
	var h, m int
	_, err := fmt.Sscanf(hhmm, "%d:%d", &h, &m)
	if err != nil {
		return time.Time{}, err
	}
	if h < 0 || h > 23 || m < 0 || m > 59 {
		return time.Time{}, fmt.Errorf("time out of range")
	}
	y, mo, d := dayUTC.UTC().Date()
	return time.Date(y, mo, d, h, m, 0, 0, time.UTC), nil
}

// GenerateDaySlots строит 30-минутные интервалы внутри [start,end) для указанного дня UTC.
// Если день не входит в daysOfWeek API-формата, возвращает пустой срез.
func GenerateDaySlots(dayUTC time.Time, daysOfWeek []int, startHHMM, endHHMM string) ([]Slot, error) {
	apiD := APIWeekdayFromTime(dayUTC)
	if !DayAllowed(daysOfWeek, apiD) {
		return nil, nil
	}
	dayStart := time.Date(dayUTC.UTC().Year(), dayUTC.UTC().Month(), dayUTC.UTC().Day(), 0, 0, 0, 0, time.UTC)
	open, err := ParseHHMM(dayStart, startHHMM)
	if err != nil {
		return nil, err
	}
	close, err := ParseHHMM(dayStart, endHHMM)
	if err != nil {
		return nil, err
	}
	if !close.After(open) {
		return nil, fmt.Errorf("end must be after start")
	}

	var out []Slot
	// Идём полчасовыми шагами: каждый слот [cur, cur+30m] должен целиком лежать в [open, close].
	for cur := open; !cur.Add(30 * time.Minute).After(close); cur = cur.Add(30 * time.Minute) {
		end := cur.Add(30 * time.Minute)
		out = append(out, Slot{
			Start: cur,
			End:   end,
		})
	}
	return out, nil
}
