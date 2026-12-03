package utils

import (
	"log"
	"os"
)

// Открываем файл для записи (создадим, если нет; дописываем в конец)
func AddLogger() {
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("не удалось открыть файл логов: %v", err)
	}
	defer file.Close()

	// Перенаправляем вывод логгера в файл
	//
	log.SetOutput(file)

}
