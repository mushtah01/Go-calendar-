
package main

import (
	"fmt"

	"github.com/mushtah01/go-1/calendar"
	"github.com/mushtah01/go-1/cmd"
	"github.com/mushtah01/go-1/storage"
	"github.com/mushtah01/go-1/logger"
	
)

func main() {

	// Инициализация логгера
	if err := logger.Init(); err != nil {
		fmt.Println("Ошибка инициализации логгера:", err)
		return
	}
	defer logger.Close() // корректное закрытие файла

	// Пример логов (5–15 шт.)
	logger.Info("Приложение запущено")
	logger.Info("Загрузка конфигурации")
	logger.Info("Конфигурация успешно загружена")
	logger.Info("Подключение к базе данных")

	// Симуляция ошибки
	logger.Error("Ошибка подключения к базе данных: timeout")

	logger.Info("Повторное подключение...")
	logger.Info("База успешно подключилась")

	logger.Info("Старт основного цикла программы")
	logger.Error("Непредвиденная ошибка при обработке запроса")
	logger.Info("Программа завершает работу")

	s := storage.NewJsonStorage(cmd.FileName)
	c := calendar.NewCalendar(s)
	
	fmt.Printf("📂 Загрузка данных...\n")
	if err := c.Load(); err != nil {
		fmt.Printf("❌ Ошибка загрузки данных: %s\n", err)
		fmt.Printf("ℹ️  Будет создан новый календарь\n")
	}
	fmt.Printf("✅ Данные успешно загружены\n")

	cli := cmd.NewCmd(c)
	cli.Run()

}






































