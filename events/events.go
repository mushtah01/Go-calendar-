package events

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/araddon/dateparse"
	"github.com/google/uuid"
	"github.com/mushtah01/go-1/reminder"
)

// Константы для валидации
const (
	MinTitleLength = 5
	MaxTitleLength = 30
	TitlePattern   = "^[a-zA-Z0-9а-яА-ЯёЁ ,\\.\\-!?]{5,30}$"
)

// Кастомные ошибки событий
var (
	ErrInvalidTitle    = errors.New("invalid title format")
	ErrInvalidDate     = errors.New("invalid date format")
	ErrInvalidPriority = errors.New("invalid priority")
	ErrEmptyReminder   = errors.New("reminder time cannot be empty")
	ErrPastReminder    = errors.New("cannot set reminder in the past")
)

type Event struct {
	ID       string             `json:"id"`
	Title    string             `json:"title"`
	StartAt  time.Time          `json:"start_at"`
	Priority Priority           `json:"priority"`
	Reminder *reminder.Reminder `json:"reminder"`
}

func createEvent(id string, title string, dateStr string, p Priority, reminder *reminder.Reminder) (Event, error) {
	if !isValidTitle(title) {
		return Event{}, fmt.Errorf("event creation failed: %w", ErrInvalidTitle)
	}

	t, err := dateparse.ParseAny(dateStr)
	if err != nil {
		return Event{}, fmt.Errorf("event creation failed: %w", ErrInvalidDate)
	}

	if err := p.Validate(); err != nil {
		return Event{}, fmt.Errorf("event creation failed: %w", ErrInvalidPriority)
	}

	return Event{
		ID:       id,
		Title:    strings.TrimSpace(title),
		StartAt:  t,
		Priority: p,
		Reminder: reminder,
	}, nil
}

func NewEvent(title string, dateStr string, priority Priority) (*Event, error) {
	event, err := createEvent(generateUUID(), title, dateStr, priority, nil)
	if err != nil {
		return nil, fmt.Errorf("can't create new event: %w", err)
	}
	return &event, nil
}

func generateUUID() string {
	return uuid.New().String()
}

func (e *Event) Update(title string, dateStr string, priority Priority) error {
	updatedEvent, err := createEvent(e.ID, title, dateStr, priority, e.Reminder)
	if err != nil {
		return fmt.Errorf("can't update event %q: %w", e.ID, err)
	}
	e.Title = updatedEvent.Title
	e.StartAt = updatedEvent.StartAt
	e.Priority = updatedEvent.Priority
	return nil
}

func (e *Event) AddReminder(message string, at string, callback func(string)) error {
	at = strings.TrimSpace(at)
	if at == "" {
		return fmt.Errorf("can't add reminder to event %q: %w", e.Title, ErrEmptyReminder)
	}

	var t time.Time

	if d, err := time.ParseDuration(at); err == nil {
		if d <= 0 {
			return fmt.Errorf("can't add reminder to event %q: %w", e.Title, ErrPastReminder)
		}
		t = time.Now().Add(d)
	} else {
		tt, err2 := reminder.ParseLocal(at)
		if err2 != nil {
			return fmt.Errorf("can't add reminder to event %q: %w", e.Title, ErrInvalidDate)
		}
		t = tt
	}

	r, err := reminder.NewReminder(message, t, callback)
	if err != nil {
		return fmt.Errorf("can't add reminder to event %q: %w", e.Title, err)
	}
	e.Reminder = r
	r.Start()
	return nil
}

func (e *Event) RemoveReminder() {
	if e.Reminder != nil {
		e.Reminder.Stop()
		e.Reminder = nil
	}
}

func isValidTitle(title string) bool {
	if len(title) < MinTitleLength || len(title) > MaxTitleLength {
		return false
	}
	matched, err := regexp.MatchString(TitlePattern, title)
	if err != nil {
		return false
	}
	return matched
}



















