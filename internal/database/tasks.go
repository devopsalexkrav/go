// Пакет database - продолжение
// Этот файл содержит функции для работы с задачами в базе данных
package database

// Импортируем необходимые пакеты
import (
	"database/sql" // Стандартная библиотека для работы с SQL базами данных
	"fmt"          // Пакет для форматирования строк
	"time"         // Пакет для работы со временем

	"restapi-tasks/internal/models" // Импортируем наши модели данных

	"github.com/jmoiron/sqlx" // Библиотека sqlx для удобной работы с БД
)

// TaskStore - структура, которая содержит методы для работы с задачами в БД
// Это паттерн Repository - отделяем логику работы с БД от бизнес-логики
type TaskStore struct {
	// db - подключение к базе данных
	// *sqlx.DB - указатель, т.к. мы не хотим копировать весь объект БД
	db *sqlx.DB
}

// NewTaskStore - конструктор (функция-создатель) для TaskStore
// Принимает подключение к БД и возвращает новый экземпляр TaskStore
func NewTaskStore(db *sqlx.DB) *TaskStore {
	// &TaskStore{} создает новый экземпляр структуры и возвращает указатель на него
	return &TaskStore{
		db: db, // Сохраняем переданное подключение к БД
	}
}

// GetAll возвращает все задачи из базы данных
// Возвращает слайс (массив переменной длины) задач и ошибку
func (s *TaskStore) GetAll() ([]models.Task, error) {
	// Создаем пустой слайс для хранения задач
	// []models.Task - слайс структур Task
	var tasks []models.Task

	// SQL запрос для получения всех задач, отсортированных по времени создания
	// ORDER BY created_at DESC - сортировка от новых к старым
	query := `
		SELECT id, title, description, completed, created_at, updated_at
		FROM tasks
		ORDER BY created_at DESC
	`

	// Select выполняет запрос и автоматически заполняет слайс tasks
	// &tasks - передаем адрес слайса, чтобы функция могла его изменить
	err := s.db.Select(&tasks, query)

	// Проверяем наличие ошибки
	if err != nil {
		// Возвращаем nil (пустой слайс) и ошибку с описанием
		return nil, fmt.Errorf("ошибка получения всех задач: %w", err)
	}

	// Возвращаем полученные задачи и nil (нет ошибки)
	return tasks, nil
}

// GetByID возвращает одну задачу по её ID
// Принимает ID задачи (целое число) и возвращает задачу и ошибку
func (s *TaskStore) GetByID(id int) (*models.Task, error) {
	// Создаем переменную для хранения найденной задачи
	var task models.Task

	// SQL запрос для получения задачи по ID
	// $1 - это placeholder (заполнитель) для параметра, защита от SQL инъекций
	query := `
		SELECT id, title, description, completed, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	// Get выполняет запрос и заполняет одну структуру
	// &task - адрес структуры для заполнения
	// id - значение для подстановки вместо $1
	err := s.db.Get(&task, query, id)

	// Проверяем особый случай - задача не найдена
	if err == sql.ErrNoRows {
		// sql.ErrNoRows - стандартная ошибка, когда запрос не вернул ни одной строки
		return nil, fmt.Errorf("задача с ID %d не найдена", id)
	}

	// Проверяем другие возможные ошибки
	if err != nil {
		return nil, fmt.Errorf("ошибка получения задачи: %w", err)
	}

	// Возвращаем найденную задачу и nil (нет ошибки)
	return &task, nil
}

// Create создает новую задачу в базе данных
// Принимает данные для создания и возвращает созданную задачу с сгенерированным ID
func (s *TaskStore) Create(input models.CreateTaskInput) (*models.Task, error) {
	// Создаем переменную для хранения созданной задачи
	var task models.Task

	// SQL запрос для вставки новой задачи
	// INSERT INTO - команда для добавления новой записи
	// RETURNING * - возвращает все поля созданной записи (включая автогенерируемые)
	query := `
		INSERT INTO tasks (title, description, completed, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, title, description, completed, created_at, updated_at
	`

	// time.Now() получает текущее время
	now := time.Now()

	// QueryRowx выполняет запрос и возвращает одну строку
	// Scan сканирует результат в поля структуры task
	// $1, $2, $3, $4, $5 - placeholders, заменяются на переданные параметры по порядку
	err := s.db.QueryRowx(
		query,
		input.Title,       // $1 - заголовок
		input.Description, // $2 - описание
		input.Completed,   // $3 - статус завершения
		now,               // $4 - время создания
		now,               // $5 - время обновления
	).StructScan(&task)

	// Проверяем наличие ошибки
	if err != nil {
		return nil, fmt.Errorf("ошибка создания задачи: %w", err)
	}

	// Возвращаем созданную задачу с сгенерированным ID
	return &task, nil
}

// Update обновляет существующую задачу в базе данных
// Принимает ID задачи и данные для обновления
func (s *TaskStore) Update(id int, input models.UpdateTaskInput) (*models.Task, error) {
	// Сначала получаем существующую задачу из БД
	task, err := s.GetByID(id)
	if err != nil {
		// Если задача не найдена, возвращаем ошибку
		return nil, err
	}

	// Обновляем поля задачи только если они были переданы в input
	// input.Title != nil проверяет, был ли передан новый заголовок
	if input.Title != nil {
		// *input.Title - разыменование указателя, получаем значение
		task.Title = *input.Title
	}

	// Аналогично проверяем и обновляем описание
	if input.Description != nil {
		task.Description = *input.Description
	}

	// Аналогично проверяем и обновляем статус
	if input.Completed != nil {
		task.Completed = *input.Completed
	}

	// Обновляем время последнего изменения
	task.UpdatedAt = time.Now()

	// SQL запрос для обновления задачи
	// UPDATE - команда для изменения существующей записи
	// SET - указываем какие поля обновить
	// WHERE - условие, какую запись обновлять
	query := `
		UPDATE tasks
		SET title = $1, description = $2, completed = $3, updated_at = $4
		WHERE id = $5
		RETURNING id, title, description, completed, created_at, updated_at
	`

	// Создаем переменную для обновленной задачи
	var updatedTask models.Task

	// Выполняем запрос и получаем обновленную задачу
	err = s.db.QueryRowx(
		query,
		task.Title,       // $1 - новый заголовок
		task.Description, // $2 - новое описание
		task.Completed,   // $3 - новый статус
		task.UpdatedAt,   // $4 - новое время обновления
		id,               // $5 - ID задачи для обновления
	).StructScan(&updatedTask)

	// Проверяем наличие ошибки
	if err != nil {
		return nil, fmt.Errorf("ошибка обновления задачи: %w", err)
	}

	// Возвращаем обновленную задачу
	return &updatedTask, nil
}

// Delete удаляет задачу из базы данных по её ID
// Возвращает только ошибку, т.к. удаленную задачу возвращать не нужно
func (s *TaskStore) Delete(id int) error {
	// SQL запрос для удаления задачи
	// DELETE FROM - команда для удаления записи
	// WHERE - условие, какую запись удалять
	query := `
		DELETE FROM tasks
		WHERE id = $1
	`

	// Exec выполняет запрос без возврата строк
	// result содержит информацию о выполненном запросе
	result, err := s.db.Exec(query, id)

	// Проверяем наличие ошибки при выполнении запроса
	if err != nil {
		return fmt.Errorf("ошибка удаления задачи: %w", err)
	}

	// RowsAffected возвращает количество затронутых (удаленных) строк
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка проверки результата удаления: %w", err)
	}

	// Если не было удалено ни одной строки, значит задачи с таким ID не существует
	if rowsAffected == 0 {
		return fmt.Errorf("задача с ID %d не найдена", id)
	}

	// Возвращаем nil - операция прошла успешно
	return nil
}
