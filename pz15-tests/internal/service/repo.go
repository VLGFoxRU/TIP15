package service

import "fmt"

// User - модель пользователя
type User struct {
	ID    int64
	Email string
}

// ErrNotFound - ошибка когда пользователь не найден
var ErrNotFound = fmt.Errorf("user not found")

// UserRepo - интерфейс репозитория для изоляции от БД
type UserRepo interface {
	ByEmail(email string) (User, error)
}
