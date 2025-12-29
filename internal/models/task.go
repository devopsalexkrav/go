// Пакет models содержит структуры данных (модели), которые представляют сущности нашего приложения
package models

// Импортируем пакет time для работы с датами и временем
import "time"

// Task - структура, представляющая задачу в нашей системе
// Структура - это пользовательский тип данных, который группирует связанные поля вместе
type Task struct {
	// ID - уникальный идентификатор задачи
	// int - целочисленный тип данных
	// `json:"id"` - тег, который указывает, как это поле будет называться в JSON
	// `db:"id"` - тег для библиотеки sqlx, указывает на название колонки в БД
	ID int `json:"id" db:"id"`

	// Title - заголовок задачи
	// string - строковый тип данных
	Title string `json:"title" db:"title"`

	// Description - описание задачи
	// string - строка, может быть пустой
	Description string `json:"description" db:"description"`

	// Completed - флаг, показывающий, завершена ли задача
	// bool - булевый тип, может быть true или false
	Completed bool `json:"completed" db:"completed"`

	// CreatedAt - время создания задачи
	// time.Time - тип для хранения даты и времени из стандартной библиотеки Go
	CreatedAt time.Time `json:"created_at" db:"created_at"`

	// UpdatedAt - время последнего обновления задачи
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// CreateTaskInput - структура для данных при создании новой задачи
// Используется для валидации входящих данных от клиента
// Не включает ID и временные метки, т.к. они генерируются автоматически
type CreateTaskInput struct {
	// Title - заголовок новой задачи (обязательное поле)
	Title string `json:"title"`

	// Description - описание новой задачи (необязательное поле)
	Description string `json:"description"`

	// Completed - статус задачи при создании (по умолчанию false)
	Completed bool `json:"completed"`
}

// UpdateTaskInput - структура для данных при обновлении существующей задачи
// Все поля необязательные - клиент может обновить только нужные поля
type UpdateTaskInput struct {
	// Title - новый заголовок задачи
	// *string - указатель на строку, позволяет отличить "пустое значение" от "не передано"
	Title *string `json:"title"`

	// Description - новое описание задачи
	Description *string `json:"description"`

	// Completed - новый статус завершения задачи
	// *bool - указатель на bool
	Completed *bool `json:"completed"`
}
