package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/c-bata/go-prompt"
	"github.com/google/shlex"

	"github.com/mushtah01/go-1/calendar"
	"github.com/mushtah01/go-1/events"
	"github.com/mushtah01/go-1/reminder"
)

const FileName = "calendar.json"

// LogEntry представляет структурированную запись лога
type LogEntry struct {
	Timestamp time.Time
	Type      string // "input", "output", "notification", "error"
	Message   string
}

// Logger управляет логом команд
type Logger struct {
	mu      sync.Mutex
	entries []LogEntry
}

func NewLogger() *Logger {
	return &Logger{
		entries: make([]LogEntry, 0),
	}
}

func (l *Logger) Add(entryType, message string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, LogEntry{
		Timestamp: time.Now(),
		Type:      entryType,
		Message:   strings.TrimSpace(message),
	})
}

func (l *Logger) GetAll() []LogEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	result := make([]LogEntry, len(l.entries))
	copy(result, l.entries)
	return result
}

func (l *Logger) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = make([]LogEntry, 0)
}

type Cmd struct {
	calendar *calendar.Calendar
	logger   *Logger
}

func NewCmd(c *calendar.Calendar) *Cmd {
	return &Cmd{
		calendar: c,
		logger:   NewLogger(),
	}
}

func (c *Cmd) print(msg string) {
	fmt.Println(msg)
	c.logger.Add("output", msg)
}

func (c *Cmd) printError(err error) {
	// Логируем полную ошибку для отладки
	c.logger.Add("error", "FULL ERROR: "+err.Error())
	
	// Пользовательские сообщения на основе типа ошибки
	userMsg := c.getUserFriendlyError(err)
	fmt.Println("❌ " + userMsg)
	c.logger.Add("error", userMsg)
}

// getUserFriendlyError возвращает понятное пользователю сообщение об ошибке
func (c *Cmd) getUserFriendlyError(err error) string {
	switch {
	case errors.Is(err, reminder.ErrEmptyMessage):
		return "Сообщение напоминания не может быть пустым"
		
	case errors.Is(err, reminder.ErrTimeInPast):
		return "Нельзя установить напоминание в прошлом"
		
	case errors.Is(err, reminder.ErrInvalidTime):
		return "Некорректное время напоминания"
		
	case errors.Is(err, events.ErrInvalidTitle):
		return "Название события должно содержать 5-30 символов (буквы, цифры, пробелы, запятые, точки)"
		
	case errors.Is(err, events.ErrInvalidDate):
		return "Некорректный формат даты. Используйте 'ГГГГ-ММ-ДД ЧЧ:ММ' или другой распознаваемый формат"
		
	case errors.Is(err, events.ErrInvalidPriority):
		return "Некорректный приоритет. Используйте: low, medium или high"
		
	case errors.Is(err, events.ErrEmptyReminder):
		return "Время напоминания не может быть пустым"
		
	case errors.Is(err, calendar.ErrEventNotFound):
		return "Событие не найдено"
		
	case errors.Is(err, calendar.ErrEventDuplicate):
		return "Событие с таким названием и временем уже существует"
		
	case errors.Is(err, calendar.ErrNoReminder):
		return "У события нет напоминания"
		
	case errors.Is(err, calendar.ErrStorage):
		return "Ошибка сохранения данных"
		
	case errors.Is(err, calendar.ErrJSON):
		return "Ошибка обработки данных"
		
	default:
		// Для неизвестных ошибок возвращаем общее сообщение
		return "Произошла ошибка. Попробуйте еще раз"
	}
}

func (c *Cmd) executor(input string) {
	input = strings.TrimSpace(input)
	if input == "" {
		return
	}

	c.logger.Add("input", input)

	parts, err := shlex.Split(input)
	if err != nil {
		c.printError(fmt.Errorf("command parsing failed: %w", err))
		return
	}

	cmd := strings.ToLower(parts[0])

	switch cmd {
	case "add":
		c.handleAdd(parts)
	case "list":
		c.handleList()
	case "remove":
		c.handleRemove(parts)
	case "update":
		c.handleUpdate(parts)
	case "remind":
        c.handleRemind(parts)
	case "cancel-remind":
		c.handleCancelRemind(parts)
	case "help":
		c.handleHelp()
	case "log":
		c.handleLog()
	case "exit":
		c.handleExit()
	default:
		c.print("Неизвестная команда — введите 'help' для списка команд")
	}
}


func (c *Cmd) completer(d prompt.Document) []prompt.Suggest {
	if strings.Contains(d.TextBeforeCursor(), " ") {
		return []prompt.Suggest{}
	}
	suggestions := []prompt.Suggest{
		{Text: "add", Description: "Добавить событие"},
		{Text: "list", Description: "Показать все события"},
		{Text: "update", Description: "Обновить событие"},
		{Text: "remove", Description: "Удалить событие"},
		{Text: "remind", Description: "Добавить напоминание"},
		{Text: "cancel-remind", Description: "Отменить напоминание"},
		{Text: "log", Description: "Показать лог"},
		{Text: "help", Description: "Список команд"},
		{Text: "exit", Description: "Выход"},
	}
	return prompt.FilterHasPrefix(suggestions, d.GetWordBeforeCursor(), true)
}

func (c *Cmd) Run() {
	// Записываем запуск программы
	c.logger.Add("system", "Программа запущена")

	go func() {
		for msg := range c.calendar.GetNotificationChan() {
			c.print("🔔 " + msg)
		}
	}()

	p := prompt.New(
		c.executor,
		c.completer,
		prompt.OptionPrefix("> "),
		prompt.OptionMaxSuggestion(3),
	)
	p.Run()
}

const (
	addFormat          = "add <\"название\"> <\"дата\"> <приоритет>"
	removeFormat       = "remove <ID>"
	updateFormat       = "update <ID> <\"название\"> <\"дата\"> <приоритет>"
	remindFormat       = "remind <ID> <\"сообщение\"> <\"дата\"|duration>"
	cancelRemindFormat = "cancel-remind <ID>"
)


func (c *Cmd) handleAdd(parts []string) {
	if len(parts) < 4 {
		c.print("Формат: " + addFormat)
		c.print("Пример: add \"Важная встреча\" \"2024-01-15 14:30\" high")
		return
	}

	title := parts[1]
	date := parts[2]
	priority := events.Priority(parts[3])

	e, err := c.calendar.AddEvent(title, date, priority)
	if err != nil {
		c.printError(err)
		return
	}

	c.print(fmt.Sprintf("✅ Событие \"%s\" добавлено (ID: %s)", e.Title, e.ID))
}


func (c *Cmd) handleList() {
	eventsList := c.calendar.GetEvents()
	if len(eventsList) == 0 {
		c.print("📅 Календарь пуст.")
		return
	}

	header := fmt.Sprintf("|%-37s|%-51s|%-17s|%-7s", "ID", "Событие", "Дата-время", "Приоритет")
	c.print(header)
	c.print(strings.Repeat("-", 120))

	for _, e := range eventsList {
		dots := strings.Repeat(".", 50-utf8.RuneCountInString(e.Title))
		line := fmt.Sprintf(
			"|%-37s|%-51s|%-17s|%-7s",
			e.ID,
			e.Title+dots,
			e.StartAt.Format(reminder.LayoutFormat),
			e.Priority,
		)
		c.print(line)
	}
}

func (c *Cmd) handleRemove(parts []string) {
	if len(parts) < 2 {
		c.print("Формат: " + removeFormat)
		return
	}

	id := parts[1]
	e, err := c.calendar.DeleteEvent(id)
	if err != nil {
		c.printError(err)
		return
	}

	c.print(fmt.Sprintf("🗑️ Удалено событие \"%s\"", e.Title))
}

func (c *Cmd) handleUpdate(parts []string) {
	if len(parts) < 5 {
		c.print("Формат: " + updateFormat)
		c.print("Пример: update abc123 \"Новое название\" \"2024-01-16 15:00\" medium")
		return
	}

	id := parts[1]
	newTitle := parts[2]
	newDate := parts[3]
	newPriority := events.Priority(parts[4])

	oldTitle, newTitle, err := c.calendar.EditEvent(id, newTitle, newDate, newPriority)
	if err != nil {
		c.printError(err)
		return
	}

	c.print(fmt.Sprintf("✏️ Изменено событие \"%s\" на \"%s\"", oldTitle, newTitle))
}



func (c *Cmd) handleRemind(parts []string) {
	if len(parts) < 4 {
		c.print("Формат: " + remindFormat)
		c.print("Примеры:")
		c.print("  remind abc123 \"Не опоздать\" \"2024-01-15 14:00\"")
		c.print("  remind abc123 \"Скоро начало\" \"30m\"")
		return
	}

	id := parts[1]
	message := strings.TrimSpace(parts[2])
	at := parts[3]

	if err := c.calendar.SetEventReminder(id, message, at); err != nil {
		c.printError(err)
		return
	}

	c.print(fmt.Sprintf("⏰ Напоминание добавлено: \"%s\"", message))
}


func (c *Cmd) handleCancelRemind(parts []string) {
	if len(parts) < 2 {
		c.print("Формат: " + cancelRemindFormat)
		return
	}

	id := parts[1]
	err := c.calendar.CancelEventReminder(id)
	if err != nil {
		c.printError(err)
		return
	}

	c.print("❌ Напоминание отменено")
}

func (c *Cmd) handleHelp() {
	help := `
📋 Доступные команды:

  add <"название"> <"дата"> <приоритет>       - добавить событие
  remove <ID>                                 - удалить событие
  update <ID> <"название"> <"дата"> <приоритет> - обновить событие
  list                                        - показать события
  remind <ID> <"сообщение"> <"дата"|duration> - добавить напоминание
  cancel-remind <ID>                          - отменить напоминание
  log                                         - вывести лог
  exit                                        - выход

📝 Примеры:
  add "Созвон с командой" "2024-01-15 14:30" high
  remind abc123 "Подготовить документы" "2024-01-15 14:00"
  remind abc123 "Скоро начало" "15m"

🎯 Приоритеты: low, medium, high
⏰ Формат даты: ГГГГ-ММ-ДД ЧЧ:ММ (например: 2024-01-15 14:30)
⏱️ Duration: 1h30m, 15m, 2h и т.д.
`
	c.print(help)
}

func (c *Cmd) handleLog() {
	entries := c.logger.GetAll()

	if len(entries) == 0 {
		c.print("📝 Лог пуст.")
		return
	}

	c.print("╔════════════════════════════════════════════════════════════════════╗")
	c.print("║                            ИСТОРИЯ КОМАНД                         ║")
	c.print("╠════════════════════════════════════════════════════════════════════╣")

	for i, entry := range entries {
		timeStr := entry.Timestamp.Format("15:04:05")
		icon := getIconForType(entry.Type)
		c.print(fmt.Sprintf("║ %3d. [%s] %s %-12s: %-40s ║", 
			i+1, timeStr, icon, entry.Type, truncate(entry.Message, 40)))
	}

	c.print("╠════════════════════════════════════════════════════════════════════╣")
	c.print(fmt.Sprintf("║ Всего записей: %-54d ║", len(entries)))
	c.print("╚════════════════════════════════════════════════════════════════════╝")
}

func (c *Cmd) handleExit() {
	c.print("💾 Сохранение данных...")
	err := c.calendar.Save()
	if err != nil {
		c.printError(err)
	} else {
		c.print("✅ Данные успешно сохранены")
	}

	c.calendar.Cleanup()
	c.print("👋 Работа завершена")
	os.Exit(0)
}

// Вспомогательные функции
func getIconForType(entryType string) string {
	switch entryType {
	case "input":
		return "📥"
	case "output":
		return "📤"
	case "notification":
		return "🔔"
	case "error":
		return "❌"
	case "system":
		return "⚙️"
	default:
		return "📄"
	}
}

func truncate(s string, maxLen int) string {
	if utf8.RuneCountInString(s) <= maxLen {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxLen-3]) + "..."
}

















