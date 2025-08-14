package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"first/3107/internal/models"
	"first/3107/internal/storage"
	"first/3107/internal/utils"
)

type TaskHandler struct {
	storage *storage.SQLiteStorage
}

func NewTaskHandler(storage *storage.SQLiteStorage) *TaskHandler {
	return &TaskHandler{storage: storage}
}

// GetTasks возвращает список задач
func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Проверяем, есть ли search
	searchQuery := r.URL.Query().Get("search")
	limit := 50

	// Можно опционально добавлять limit
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	var tasks []*models.Task
	var err error

	if searchQuery != "" {
		// Если есть search, то вызываем поиск
		tasks, err = h.storage.SearchTasks(searchQuery, limit)
	} else {
		// Иначе обычное получение
		tasks, err = h.storage.GetTasks(limit)
	}

	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	if tasks == nil {
		tasks = []*models.Task{}
	}

	response := map[string][]*models.Task{"tasks": tasks}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, `{"error": "failed to encode response"}`, http.StatusInternalServerError)
	}
}

func (h *TaskHandler) SearchTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	searchQuery := r.URL.Query().Get("query")

	// Можно также ограничение на количество задач из query (?limit=20)
	limitStr := r.URL.Query().Get("limit")
	limit := 50
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	// Получаем задачи с фильтром
	tasks, err := h.storage.SearchTasks(searchQuery, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	// Готовим ответ
	if tasks == nil {
		tasks = []*models.Task{}
	}
	response := map[string][]*models.Task{"tasks": tasks}

	// Отправляем JSON
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, `{"error": "failed to encode response"}`, http.StatusInternalServerError)
	}
}

// AddTask добавляет новую задачу
func (h *TaskHandler) AddTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var t models.Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, `{"error": "Ошибка декодирования JSON"}`, http.StatusBadRequest)
		return
	}

	// Валидация
	if err := h.validateTask(&t); err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	// Если дата пустая или "today", ставим сегодняшнюю дату
	if t.Date == "" || t.Date == "today" {
		t.Date = time.Now().Format("20060102")
	}

	// Проверяем дату и правило повторения
	if err := h.validateDateAndRepeat(t.Date, t.Repeat); err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	// Если задача в прошлом и есть правило повторения, вычисляем следующую дату
	now := time.Now()
	if t.Repeat != "" {
		if taskDate, err := time.Parse("20060102", t.Date); err == nil && taskDate.Before(now) {
			if nextDate, err := utils.NextDate(now, t.Date, t.Repeat); err == nil && nextDate != "" {
				t.Date = nextDate
			}
		}
	}

	id, err := h.storage.AddTask(&t)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"id": strconv.FormatInt(id, 10)})
}

// GetTask возвращает задачу по ID
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, `{"error": "Не указан идентификатор"}`, http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, `{"error": "Неверный идентификатор"}`, http.StatusBadRequest)
		return
	}

	task, err := h.storage.GetTask(id)
	if err != nil {
		http.Error(w, `{"error": "Задача не найдена"}`, http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(task)
}

// UpdateTask обновляет задачу
func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var updateData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updateData); err != nil {
		http.Error(w, `{"error": "Ошибка декодирования JSON"}`, http.StatusBadRequest)
		return
	}

	idStr, ok := updateData["id"].(string)
	if !ok || idStr == "" {
		http.Error(w, `{"error": "Не указан идентификатор"}`, http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, `{"error": "Неверный идентификатор"}`, http.StatusBadRequest)
		return
	}

	// Получаем существующую задачу
	existingTask, err := h.storage.GetTask(id)
	if err != nil {
		http.Error(w, `{"error": "Задача не найдена"}`, http.StatusBadRequest)
		return
	}

	// Обновляем поля
	if title, ok := updateData["title"].(string); ok {
		existingTask.Title = title
	}
	if comment, ok := updateData["comment"].(string); ok {
		existingTask.Comment = comment
	}
	if repeat, ok := updateData["repeat"].(string); ok {
		existingTask.Repeat = repeat
	}
	if date, ok := updateData["date"].(string); ok {
		existingTask.Date = date
	}

	// Валидация
	if err := h.validateTask(existingTask); err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	if err := h.validateDateAndRepeat(existingTask.Date, existingTask.Repeat); err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	// Проверяем, что дата не в прошлом
	now := time.Now()
	if taskDate, err := time.Parse("20060102", existingTask.Date); err == nil && taskDate.Before(now) {
		if existingTask.Repeat == "" {
			existingTask.Date = now.Format("20060102")
		} else {
			if nextDate, err := utils.NextDate(now, existingTask.Date, existingTask.Repeat); err == nil && nextDate != "" {
				existingTask.Date = nextDate
			}
		}
	}

	if err := h.storage.UpdateTask(existingTask); err != nil {
		http.Error(w, `{"error": "Некорректный идентификатор для обновления задачи"}`, http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{})
}

// DeleteTask удаляет задачу
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, `{"error": "Не указан идентификатор"}`, http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, `{"error": "Неверный идентификатор"}`, http.StatusBadRequest)
		return
	}

	if err := h.storage.DeleteTask(id); err != nil {
		http.Error(w, `{"error": "Задача не найдена"}`, http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{})
}

// DoneTask отмечает задачу как выполненную
func (h *TaskHandler) DoneTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, `{"error": "Не указан идентификатор"}`, http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, `{"error": "Неверный идентификатор"}`, http.StatusBadRequest)
		return
	}

	task, err := h.storage.GetTask(id)
	if err != nil {
		http.Error(w, `{"error": "Задача не найдена"}`, http.StatusBadRequest)
		return
	}

	// Если нет правила повторения, удаляем задачу
	if task.Repeat == "" {
		if err := h.storage.DeleteTask(id); err != nil {
			http.Error(w, `{"error": "Ошибка удаления задачи"}`, http.StatusInternalServerError)
			return
		}
	} else {
		// Если есть правило повторения, вычисляем следующую дату
		now := time.Now()
		nextDate, err := utils.NextDate(now, task.Date, task.Repeat)
		if err != nil || nextDate == "" {
			// Если не удалось вычислить следующую дату, удаляем задачу
			if err := h.storage.DeleteTask(id); err != nil {
				http.Error(w, `{"error": "Ошибка удаления задачи"}`, http.StatusInternalServerError)
				return
			}
		} else {
			// Обновляем дату задачи
			task.Date = nextDate
			if err := h.storage.UpdateTask(task); err != nil {
				http.Error(w, `{"error": "Ошибка обновления задачи"}`, http.StatusInternalServerError)
				return
			}
		}
	}

	json.NewEncoder(w).Encode(map[string]string{})
}

// NextDate API endpoint для вычисления следующей даты

func (h *TaskHandler) NextDate(w http.ResponseWriter, r *http.Request) {
	now := r.URL.Query().Get("now")
	date := r.URL.Query().Get("date")
	repeat := r.URL.Query().Get("repeat")

	if now == "" || date == "" {
		w.Write([]byte(""))
		return
	}

	nowTime, err := time.Parse("20060102", now)
	if err != nil {
		w.Write([]byte(""))
		return
	}

	nextDate, err := utils.NextDate(nowTime, date, repeat)
	if err != nil {
		w.Write([]byte(""))
		return
	}

	w.Write([]byte(nextDate))
}

func (h *TaskHandler) validateTask(t *models.Task) error {
	if strings.TrimSpace(t.Title) == "" {
		return fmt.Errorf("Не указан заголовок задачи")
	}
	return nil
}

func (h *TaskHandler) validateDateAndRepeat(date, repeat string) error {
	// Проверяем формат даты
	if _, err := time.Parse("20060102", date); err != nil {
		return fmt.Errorf("Дата представлена в формате, отличном от 20060102")
	}

	// Проверяем правило повторения
	if repeat != "" {
		now := time.Now()
		if _, err := utils.NextDate(now, date, repeat); err != nil {
			return fmt.Errorf("Правило повторения указано в неправильном формате")
		}
	}

	return nil
}
