package respond

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// JSON устанавливает тип контета JSON, записывает статус и кодирует сообщения
//
// v = Объект для кодирования в тело сообщения
func JSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}

// Error зашивает ошибку в JSON ответ
func Error(w http.ResponseWriter, status int, message string) {
	if err := JSON(w, status, map[string]string{"error": message}); err != nil {
		slog.Error("Ошибка кодирования ошибки в JSON", "error", err)
	}
}
