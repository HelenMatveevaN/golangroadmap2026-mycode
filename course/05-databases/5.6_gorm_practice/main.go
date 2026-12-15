package main

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

/*type User struct {
	ID        uint   `gorm:"primaryKey"`
	Email     string `gorm:"size:255;uniqueIndex;not null"`
	Name      string `gorm:"size:255;not null"`
	Age       uint   `gorm:"not null;check:age >= 0"`
	CreatedAt time.Time
	UpdatedAt time.Time
}*/

// Author — автор книг (отношение Has Many: у одного автора много книг)
type Author struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"size:255;not null"`
	Books     []Book `gorm:"foreignKey:AuthorID"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// BeforeCreate — хук GORM, который срабатывает автоматически перед вставкой автора в БД
func (a *Author) BeforeCreate(tx *gorm.DB) error {
	a.Name = strings.TrimSpace(a.Name)
	if a.Name == "" {
		return errors.New("имя автора не может быть пустым")
	}
	log.Printf("[HOOK BeforeCreate] Подготовка к сохранению автора: %q", a.Name)
	return nil
}

// Book — книга, привязанная к автору через внешний ключ AuthorID
type Book struct {
	ID        uint   `gorm:"primaryKey"`
	AuthorID  uint   `gorm:"not null;index"`
	Title     string `gorm:"size:255;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"` // включает механизм Soft Delete
}

func main() {
	dsn := "host=127.0.0.1 user=sakila password=sakila dbname=gorm_practice port=5432 sslmode=disable"

	// Подключаемся к БД с включённым логированием всех SQL-запросов (очень полезно при изучении GORM)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("не удалось подключиться к базе данных: %v", err)
	}

	// Автоматически создаём/обновляем таблицу по структуре User
	if err := db.AutoMigrate(&Author{}, &Book{}); err != nil {
		log.Fatalf("ошибка AutoMigrate: %v", err)
	}

	fmt.Println("Успешное подключение к PostgreSQL через GORM и миграция таблицы users!")

	authors := []Author{
		{
			Name: "  Лев Толстой  ", // пробелы по краям уберёт наш Hook BeforeCreate!
			Books: []Book{
				{Title: "Война и мир"},
				{Title: "Анна Каренина"},
			},
		},
		{
			Name: "Фёдор Достоевский",
			Books: []Book{
				{Title: "Преступление и наказание"},
				{Title: "Идиот"},
			},
		},
		{
			Name: "Антон Чехов",
			Books: []Book{
				{Title: "Вишнёвый сад"},
				{Title: "Чайка"},
			},
		},
	}
	db.Create(&authors)

	fmt.Println("\n=== СПОСОБ А: ПРОБЛЕМА N+1 ===")
	var allAuthors []Author
	db.Find(&allAuthors) // <-- 1-й запрос: SELECT * FROM authors

	for _, a := range allAuthors {
		var books []Book
		// <-- Ещё N запросов (по одному на каждого автора): SELECT * FROM books WHERE author_id = ?
		db.Where("author_id = ?", a.ID).Find(&books)
		fmt.Printf("Автор: %s, книг: %d\n", a.Name, len(books))
	}

	fmt.Println("\n=== СПОСОБ Б: РЕШЕНИЕ ЧЕРЕЗ PRELOAD ===")
	var authorsWithBooks []Author
	db.Preload("Books").Find(&authorsWithBooks) // <-- Всего 2 запроса вне зависимости от числа авторов!

	for _, a := range authorsWithBooks {
		fmt.Printf("Автор: %s, книг: %d\n", a.Name, len(a.Books))
	}

	fmt.Println("\n=== ПРОВЕРКА SOFT DELETE ===")
	db.Where("title = ?", "Чайка").Delete(&Book{})

}
