// Пакет handlers содержит обработчики HTTP запросов
// Здесь мы обрабатываем входящие запросы от клиентов и возвращаем ответы
package handlers

// Импортируем необходимые пакеты
import (
	"encoding/json" // Пакет для работы с JSON (кодирование и декодирование)
	"fmt"           // Пакет для форматирования строк
	"net/http"      // Стандартный пакет для работы с HTTP
	"strconv"       // Пакет для преобразования строк в числа и обратно
	"strings"       // Пакет для работы со строками

	"restapi-tasks/internal/database" // Импортируем наш пакет для работы с БД
	"restapi-tasks/internal/models"   // Импортируем наши модели
)

// Handler - структура, которая содержит зависимости для обработчиков
// Здесь мы храним все, что нужно обработчикам для работы
type Handler struct {
	// store - хранилище для работы с задачами в БД
	store *database.TaskStore
}

// NewHandler - конструктор для создания нового Handler
// Принимает TaskStore и возвращает новый экземпляр Handler
func NewHandler(store *database.TaskStore) *Handler {
	// Создаем и возвращаем новый Handler с переданным store
	return &Handler{
		store: store,
	}
}

// respondWithJSON отправляет JSON ответ клиенту
// Вспомогательная функция для уменьшения дублирования кода
// w - ResponseWriter для отправки ответа
// statusCode - HTTP код статуса (200, 404, 500 и т.д.)
// payload - данные, которые нужно отправить в формате JSON
func respondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	// Устанавливаем заголовок Content-Type, указываем что возвращаем JSON
	w.Header().Set("Content-Type", "application/json")

	// Устанавливаем HTTP код статуса ответа
	w.WriteHeader(statusCode)

	// json.NewEncoder создает энкодер, который пишет в ResponseWriter
	// Encode преобразует payload в JSON и отправляет клиенту
	// Если произойдет ошибка при кодировании, мы её просто игнорируем
	// т.к. заголовки уже отправлены и изменить ответ нельзя
	json.NewEncoder(w).Encode(payload)
}

// respondWithError отправляет JSON ответ с ошибкой
// Вспомогательная функция для отправки ошибок в едином формате
func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	// Создаем map (словарь/ассоциативный массив) для ошибки
	// map[string]string означает "ключи - строки, значения - строки"
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}

// GetAllTasks обрабатывает GET /tasks - получение всех задач
func (h *Handler) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	// Получаем все задачи из базы данных через наш store
	tasks, err := h.store.GetAll()

	// Проверяем, произошла ли ошибка при получении задач
	if err != nil {
		// Отправляем ошибку 500 (Internal Server Error)
		respondWithError(w, http.StatusInternalServerError, "Ошибка получения задач")
		return // Прерываем выполнение функции
	}

	// Отправляем успешный ответ 200 (OK) со списком задач
	respondWithJSON(w, http.StatusOK, tasks)
}

// GetTask обрабатывает GET /tasks/{id} - получение одной задачи по ID
func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	// Извлекаем ID из URL пути
	// r.URL.Path содержит путь запроса, например "/tasks/5"
	// Разбиваем путь по "/" и берем последний элемент (ID)
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	idStr := pathParts[0]

	// Преобразуем строку ID в целое число
	// strconv.Atoi (ASCII to Integer) конвертирует строку в число
	id, err := strconv.Atoi(idStr)

	// Проверяем, удалось ли преобразовать ID
	if err != nil {
		// Отправляем ошибку 400 (Bad Request) - некорректный запрос
		respondWithError(w, http.StatusBadRequest, "Некорректный ID задачи")
		return
	}

	// Получаем задачу из базы данных по ID
	task, err := h.store.GetByID(id)

	// Проверяем, произошла ли ошибка
	if err != nil {
		// Отправляем ошибку 404 (Not Found) - задача не найдена
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	// Отправляем успешный ответ со найденной задачей
	respondWithJSON(w, http.StatusOK, task)
}

// CreateTask обрабатывает POST /tasks - создание новой задачи
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	// Создаем переменную для хранения данных из тела запроса
	var input models.CreateTaskInput

	// json.NewDecoder создает декодер для чтения из тела запроса (r.Body)
	// Decode парсит JSON и заполняет структуру input
	err := json.NewDecoder(r.Body).Decode(&input)

	// Проверяем, удалось ли распарсить JSON
	if err != nil {
		// Отправляем ошибку 400 - некорректные данные
		respondWithError(w, http.StatusBadRequest, "Некорректные данные запроса")
		return
	}

	// Валидация: проверяем, что заголовок задачи не пустой
	// strings.TrimSpace удаляет пробелы в начале и конце строки
	if strings.TrimSpace(input.Title) == "" {
		// Отправляем ошибку 400 - заголовок обязателен
		respondWithError(w, http.StatusBadRequest, "Заголовок задачи обязателен")
		return
	}

	// Создаем задачу в базе данных
	task, err := h.store.Create(input)

	// Проверяем, произошла ли ошибка при создании
	if err != nil {
		// Отправляем ошибку 500
		respondWithError(w, http.StatusInternalServerError, "Ошибка создания задачи")
		return
	}

	// Отправляем успешный ответ 201 (Created) с созданной задачей
	// 201 означает, что ресурс был успешно создан
	respondWithJSON(w, http.StatusCreated, task)
}

// UpdateTask обрабатывает PUT /tasks/{id} - обновление существующей задачи
func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	// Извлекаем ID из URL (аналогично GetTask)
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	idStr := pathParts[0]

	// Преобразуем ID в число
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Некорректный ID задачи")
		return
	}

	// Создаем переменную для данных обновления
	var input models.UpdateTaskInput

	// Парсим JSON из тела запроса
	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Некорректные данные запроса")
		return
	}

	// Валидация: если передан заголовок, проверяем что он не пустой
	if input.Title != nil && strings.TrimSpace(*input.Title) == "" {
		respondWithError(w, http.StatusBadRequest, "Заголовок задачи не может быть пустым")
		return
	}

	// Обновляем задачу в базе данных
	task, err := h.store.Update(id, input)

	// Проверяем, произошла ли ошибка
	if err != nil {
		// Проверяем, является ли ошибка "задача не найдена"
		if strings.Contains(err.Error(), "не найдена") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, "Ошибка обновления задачи")
		}
		return
	}

	// Отправляем успешный ответ с обновленной задачей
	respondWithJSON(w, http.StatusOK, task)
}

// DeleteTask обрабатывает DELETE /tasks/{id} - удаление задачи
func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	// Извлекаем ID из URL
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	idStr := pathParts[0]

	// Преобразуем ID в число
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Некорректный ID задачи")
		return
	}

	// Удаляем задачу из базы данных
	err = h.store.Delete(id)

	// Проверяем, произошла ли ошибка
	if err != nil {
		// Проверяем, является ли ошибка "задача не найдена"
		if strings.Contains(err.Error(), "не найдена") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, "Ошибка удаления задачи")
		}
		return
	}

	// Отправляем успешный ответ с сообщением
	// 200 OK с подтверждением удаления
	respondWithJSON(w, http.StatusOK, map[string]string{
		"message": fmt.Sprintf("Задача с ID %d успешно удалена", id),
	})
}
