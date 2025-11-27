package calendar

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/mushtah01/go-1/events"
	"github.com/mushtah01/go-1/reminder"
	"github.com/mushtah01/go-1/storage"
)

const LayoutFormat = "Monday, 02 Jan 2006, 15:04"

// Кастомные ошибки календаря
var (
	ErrEventNotFound      = errors.New("event not found")
	ErrEventDuplicate     = errors.New("event with same title and time already exists")
	ErrNoReminder         = errors.New("event has no reminder")
	ErrStorage            = errors.New("storage error")
	ErrJSON               = errors.New("JSON processing error")
)

type Calendar struct {
	calendarEvents map[string]*events.Event
	storage        storage.Store
	notification   chan string
}

func NewCalendar(s storage.Store) *Calendar {
	return &Calendar{
		calendarEvents: make(map[string]*events.Event),
		storage:        s,
		notification:   make(chan string, 100),
	}
}

// GetNotificationChan возвращает канал для чтения уведомлений
func (c *Calendar) GetNotificationChan() <-chan string {
	return c.notification
}

// SendNotification отправляет уведомление
func (c *Calendar) SendNotification(msg string) {
	select {
	case c.notification <- msg:
	default:
		fmt.Printf("Предупреждение: канал уведомлений переполнен, сообщение потеряно: %s\n", msg)
	}
}

func (c *Calendar) Save() error {
	data, err := json.MarshalIndent(c.calendarEvents, " ", " ")
	if err != nil {
		return fmt.Errorf("calendar save failed: %w", ErrJSON)
	}
	
	if err := c.storage.Save(data); err != nil {
		return fmt.Errorf("calendar save failed: %w", ErrStorage)
	}
	return nil
}

func (c *Calendar) Load() error {
	data, err := c.storage.Load()
	if err != nil {
		return fmt.Errorf("calendar load failed: %w", ErrStorage)
	}
	if len(data) == 0 {
		return nil
	}
	
	if err := json.Unmarshal(data, &c.calendarEvents); err != nil {
		return fmt.Errorf("calendar load failed: %w", ErrJSON)
	}
	return nil
}

func (c *Calendar) AddEvent(title string, dateStr string, priority events.Priority) (*events.Event, error) {
	e, err := events.NewEvent(title, dateStr, priority)
	if err != nil {
		return nil, fmt.Errorf("can't add event to calendar: %w", err)
	}

	for _, existingEvent := range c.calendarEvents {
		if existingEvent.Title == e.Title && existingEvent.StartAt.Equal(e.StartAt) {
			return nil, fmt.Errorf("can't add event to calendar: %w", ErrEventDuplicate)
		}
	}

	c.calendarEvents[e.ID] = e
	return e, nil
}

func (c *Calendar) GetEvents() []*events.Event {
	eventsList := make([]*events.Event, 0, len(c.calendarEvents))
	for _, e := range c.calendarEvents {
		eventsList = append(eventsList, e)
	}
	return eventsList
}

func (c *Calendar) DeleteEvent(id string) (*events.Event, error) {
	e, exists := c.calendarEvents[id]
	if !exists {
		return nil, fmt.Errorf("can't delete event: %w", ErrEventNotFound)
	}

	delete(c.calendarEvents, id)
	return e, nil
}

func (c *Calendar) EditEvent(id string, title string, dateStr string, priority events.Priority) (string, string, error) {
	e, exists := c.calendarEvents[id]
	if !exists {
		return "", "", fmt.Errorf("can't edit event: %w", ErrEventNotFound)
	}

	oldTitle := e.Title

	if title == "_" {
		title = e.Title
	}
	if dateStr == "_" {
		dateStr = e.StartAt.Format(reminder.LayoutFormat)
	}
	if string(priority) == "_" {
		priority = e.Priority
	}

	err := e.Update(title, dateStr, priority)
	if err != nil {
		return "", "", fmt.Errorf("can't edit event %q: %w", id, err)
	}
	return oldTitle, e.Title, nil
}

func (c *Calendar) SetEventReminder(id string, message string, at string) error {
	e, exists := c.calendarEvents[id]
	if !exists {
		return fmt.Errorf("can't set reminder: %w", ErrEventNotFound)
	}
	
	if err := e.AddReminder(message, at, c.SendNotification); err != nil {
		return fmt.Errorf("can't set reminder for event %q: %w", id, err)
	}
	return nil
}

func (c *Calendar) CancelEventReminder(id string) error {
	e, exists := c.calendarEvents[id]
	if !exists {
		return fmt.Errorf("can't cancel reminder: %w", ErrEventNotFound)
	}

	if e.Reminder == nil {
		return fmt.Errorf("can't cancel reminder: %w", ErrNoReminder)
	}

	e.RemoveReminder()
	return nil
}

// Cleanup очищает ресурсы календаря
func (c *Calendar) Cleanup() {
	close(c.notification)
}



























