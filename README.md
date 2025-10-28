# Task Planner

Данный проект на Go — это веб-сервер для управления задачами (аналог TODO-листа).
Позволяет добавлять, изменять, удалять и выполнять задачи с возможностью повторения по заданному правилу.
Все данные хранятся в базе SQLite.

# Функциональность:

Добавление задачи с дедлайном и комментарием

Получение списка ближайших задач

Редактирование и удаление задач

Отметка задачи как выполненной

Поддержка повторяющихся задач (ежедневно, еженедельно, ежемесячно и т.д.)

(Опционально) аутентификация пользователей

# Технологии: 

Go, SQLite, REST API, HTML, работа с временем, тестирование.

# Ценность: 

демонстрирует навыки создания веб-сервера, работы с REST API, базами данных и реализацию логики повторяющихся задач.

# Запуск проекта

Клонируйте репозиторий:

`git clone https://github.com/c5hark/go_final_project.git`
`cd go_final_project`

Установите зависимости:

`go mod tidy`

Запустите приложение:

`go run main.go`

---

A Go web server implementing a task scheduling service similar to a TODO list.
It allows creating, editing, deleting, and completing tasks, including recurring ones based on defined rules.

# Features:

Add new tasks

Get task list

View task details

Edit tasks

Delete tasks

Mark tasks as completed with recurrence

# Technologies:

Go, SQLite, REST API, HTML, time management, testing.

# Value:

Web server development with Go, working with databases, CRUD operations implementation, REST API design, Writing and testing business logic

# Run the project

Clone the repository:

`git clone https://github.com/c5hark/go_final_project.git`
`cd go_final_project`

Install dependencies:

`go mod tidy`

Run the application:

`go run main.go`
