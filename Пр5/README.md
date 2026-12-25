# Практическое занятие №5 
по дисциплине «Технологии индустриального программирования».

# Требования
- Go 1.22 или выше
- Git

# Структура проекта
```text
Пр5/
  main.go
  db.go
  repository.go
  .env
  go.mod
```

# Скачивание и запуск
```text
git clone https://github.com/DenisK00900/TIP.git
cd TIP/Пр5
go run .
```

# Проверка в psql
```text
SELECT id, title, done, created_at FROM tasks ORDER BY id;
```
