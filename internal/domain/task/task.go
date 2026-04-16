package task

import (
	"encoding/json"
	"time"
)

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

// RecurrenceRule хранит правила повторения задачи в формате JSONB
type RecurrenceRule struct {
	Type          string    `json:"type"`                     // daily, monthly, specific_dates, parity
	Interval      int       `json:"interval,omitempty"`       // для daily: каждый N-й день
	MonthDays     []int     `json:"month_days,omitempty"`     // для monthly: числа месяца
	SpecificDates []string  `json:"specific_dates,omitempty"` // для specific: даты в формате YYYY-MM-DD
	Parity        string    `json:"parity,omitempty"`         // для parity: "even" или "odd"
}

type Task struct {
	ID          int64           `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Status      Status          `json:"status"`
	Recurrence  *RecurrenceRule `json:"recurrence,omitempty"` // nil если задача разовая
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

// Value реализует интерфейс driver.Valuer для сохранения в JSONB
func (r RecurrenceRule) Value() ([]byte, error) {
	return json.Marshal(r)
}

// Scan реализует интерфейс sql.Scanner для чтения из JSONB
func (r *RecurrenceRule) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	b := value.([]byte)
	return json.Unmarshal(b, r)
}