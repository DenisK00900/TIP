package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	// .env не обязателен; если файла нет — ошибка игнорируется
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// fallback — прямой DSN (только для учебного стенда!)
		dsn = "postgres://postgres:postgres@localhost:5432/todo?sslmode=disable"
	}

	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("openDB error: %v", err)
	}
	defer db.Close()

	repo := NewRepo(db)

	// 1) Вставим пару задач по одной
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	titles := []string{"Сделать ПЗ №5", "Купить кофе", "Проверить отчёты"}
	for _, title := range titles {
		id, err := repo.CreateTask(ctx, title)
		if err != nil {
			log.Fatalf("CreateTask error: %v", err)
		}
		log.Printf("Inserted task id=%d (%s)", id, title)
	}

	// 2) Массовая вставка через транзакцию (проверочное задание 3)
	if err := repo.CreateMany(ctx, []string{"Транзакционная задача 1", "Транзакционная задача 2"}); err != nil {
		log.Fatalf("CreateMany error: %v", err)
	}
	log.Println("Inserted 2 tasks via transaction (CreateMany)")

	// 3) Прочитаем список задач
	ctxList, cancelList := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelList()

	tasks, err := repo.ListTasks(ctxList)
	if err != nil {
		log.Fatalf("ListTasks error: %v", err)
	}

	fmt.Println("=== Tasks ===")
	for _, t := range tasks {
		fmt.Printf("#%d | %-24s | done=%-5v | %s\n",
			t.ID, t.Title, t.Done, t.CreatedAt.Format(time.RFC3339))
	}

	// 4) Проверочное задание 2: FindByID
	t2, err := repo.FindByID(ctxList, 2)
	if err != nil {
		log.Fatalf("FindByID error: %v", err)
	}
	if t2 != nil {
		fmt.Printf("=== FindByID(2) ===\n#%d | %s | done=%v | %s\n", t2.ID, t2.Title, t2.Done, t2.CreatedAt.Format(time.RFC3339))
	}

	// 5) Проверочное задание 1: ListDone(false)
	undone, err := repo.ListDone(ctxList, false)
	if err != nil {
		log.Fatalf("ListDone error: %v", err)
	}
	fmt.Printf("=== ListDone(false): %d undone tasks ===\n", len(undone))
}
