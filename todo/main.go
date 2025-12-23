package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	conn, err := sql.Open("pgx", "postgres://postgres:gfhjkm@localhost:5432/training?sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		cmd := parts[0]

		switch cmd {

		case "add":
			start := strings.Index(line, "\"")
			end := strings.LastIndex(line, "\"")

			if start == -1 || end == -1 || start == end {
				fmt.Println("нужны кавычки: add \"текст\"")
				continue
			}

			title := strings.TrimSpace(line[start+1 : end])
			if title == "" {
				fmt.Println("пустой текст задачи")
				continue
			}

			_, err := conn.Exec("INSERT INTO tasks (title) VALUES ($1)", title)
			if err != nil {
				fmt.Println("ошибка:", err)
			} else {
				fmt.Println("добавлено:", title)
			}

		case "list":
			rows, err := conn.Query("SELECT id, title, done FROM tasks ORDER BY id")
			if err != nil {
				fmt.Println("ошибка:", err)
				continue
			}

			for rows.Next() {
				var id int
				var title string
				var done bool

				if err := rows.Scan(&id, &title, &done); err != nil {
					fmt.Println("ошибка чтения:", err)
					continue
				}

				status := "не выполнено"
				if done {
					status = "готово"
				}
				fmt.Printf("[%d] %s — %s\n", id, title, status)
			}

			if err := rows.Err(); err != nil {
				fmt.Println("ошибка обхода строк:", err)
			}
			_ = rows.Close()

		case "show":
			// show <id>
			if len(parts) < 2 {
				fmt.Println("использование: show <id>")
				continue
			}

			id, err := strconv.Atoi(parts[1])
			if err != nil || id <= 0 {
				fmt.Println("id должен быть числом > 0")
				continue
			}

			var title string
			var done bool
			err = conn.QueryRow("SELECT title, done FROM tasks WHERE id = $1", id).Scan(&title, &done)
			if err == sql.ErrNoRows {
				fmt.Println("не найдено")
				continue
			}
			if err != nil {
				fmt.Println("ошибка:", err)
				continue
			}

			status := "не выполнено"
			if done {
				status = "готово"
			}
			fmt.Printf("[%d] %s — %s\n", id, title, status)

		case "done":
			// done <id>
			if len(parts) < 2 {
				fmt.Println("использование: done <id>")
				continue
			}

			id, err := strconv.Atoi(parts[1])
			if err != nil || id <= 0 {
				fmt.Println("id должен быть числом > 0")
				continue
			}

			res, err := conn.Exec("UPDATE tasks SET done = TRUE WHERE id = $1", id)
			if err != nil {
				fmt.Println("ошибка:", err)
				continue
			}

			affected, _ := res.RowsAffected()
			if affected == 0 {
				fmt.Println("не найдено")
				continue
			}

			fmt.Println("готово")

		case "delete":
			// delete <id>
			if len(parts) < 2 {
				fmt.Println("использование: delete <id>")
				continue
			}

			id, err := strconv.Atoi(parts[1])
			if err != nil || id <= 0 {
				fmt.Println("id должен быть числом > 0")
				continue
			}

			res, err := conn.Exec("DELETE FROM tasks WHERE id = $1", id)
			if err != nil {
				fmt.Println("ошибка:", err)
				continue
			}

			affected, _ := res.RowsAffected()
			if affected == 0 {
				fmt.Println("не найдено")
				continue
			}

			fmt.Println("удалено")

		case "exit":
			return

		default:
			fmt.Println("неизвестная команда")
		}
	}
}
