package logger

import (
	"log"
	"os"
)

var (
	file        *os.File
	infoLogger  *log.Logger
	errorLogger *log.Logger
)

// init — выполняется автоматически при импорте пакета
func Init() error {
	var err error

	// Открываем файл для логов
	file, err = os.OpenFile("app.log",
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
	if err != nil {
		return err
	}

	// Создаём два логгера с разными префиксами
	infoLogger = log.New(file, "INFO:  ", log.Ldate|log.Ltime|log.Lshortfile)
	errorLogger = log.New(file, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)

	return nil
}

// Закрывает файл логов — вызывается в main
func Close() {
	if file != nil {
		file.Close()
	}
}

// Уровни логов
func Info(msg string) {
	infoLogger.Output(2, msg)
}

func Error(msg string) {
	errorLogger.Output(2, msg)
}
