package reminder

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Reminder struct {
	Message  string        `json:"message"`
	At       time.Time     `json:"at"`
	Sent     bool          `json:"sent"`
	Timer    *time.Timer   `json:"-"`
	Callback func(string)  `json:"-"`
}

var (
	ErrEmptyMessage    = errors.New("message is empty")
	ErrInvalidTime     = errors.New("invalid time")
	ErrTimeInPast      = errors.New("time cannot be in the past")
)

func NewReminder(message string, at time.Time, cb func(string)) (*Reminder, error) {
	if len(strings.TrimSpace(message)) == 0 {
		return nil, fmt.Errorf("can't create reminder: %w", ErrEmptyMessage)
	}

	msg, err := validate(message, at)
	if err != nil {
		return nil, fmt.Errorf("reminder validation failed: %w", err)
	}

	return &Reminder{
		Message:  msg,
		At:       at,
		Sent:     false,
		Callback: cb,
	}, nil
}

func (r *Reminder) Send() {
	if r.Sent {
		return
	}
	if r.Callback != nil {
		r.Callback("Напоминание: " + r.Message)
	}
	r.Sent = true
}

func (r *Reminder) Stop() {
	if r.Timer != nil {
		r.Timer.Stop()
		r.Timer = nil
	}
}

func (r *Reminder) Start() {
	r.Timer = time.AfterFunc(time.Until(r.At), r.Send)
}

func validate(message string, at time.Time) (string, error) {
	message = strings.TrimSpace(message)
	if message == "" {
		return "", fmt.Errorf("message validation: %w", ErrEmptyMessage)
	}
	if at.IsZero() {
		return "", fmt.Errorf("time validation: %w", ErrInvalidTime)
	}
	if at.Before(time.Now()) {
		return "", fmt.Errorf("time validation: %w", ErrTimeInPast)
	}
	return message, nil
}

const LayoutFormat = "2006-01-02 15:04"

func ParseLocal(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	t, err := time.ParseInLocation(LayoutFormat, s, time.Local)
	if err != nil {
		return time.Time{}, fmt.Errorf("can't parse time %q: %w", s, err)
	}
	return t, nil
}




