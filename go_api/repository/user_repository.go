package repository

import (
	"database/sql"
	"fmt"
	"go-api/model"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserRepository struct {
	DB *sql.DB
}

func (r *UserRepository) Store(user model.User) (int64, error) {
	now := time.Now()

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.PasswordHash), bcrypt.DefaultCost)
	if err != nil {
		return 0, fmt.Errorf("failed to hash password: %w", err)
	}

	result, err := r.DB.Exec(`
        INSERT INTO users (
            name, email, password_hash, role, created_at, updated_at
        ) VALUES (?, ?, ?, ?, ?, ?)
    `,
		user.Name,
		user.Email,
		string(hashedPassword), // сохраняем хеш
		user.Role,
		now,
		now,
	)

	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *UserRepository) GetByID(id int64) (model.User, error) {
	var user model.User

	row := r.DB.QueryRow(`
        SELECT id, name, email, password_hash, role, created_at, updated_at 
        FROM users WHERE id = ?
    `, id)

	err := row.Scan(
		&user.ID, &user.Name, &user.Email, &user.PasswordHash,
		&user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	return user, err
}

func (r *UserRepository) GetByEmail(email string) (model.User, error) {
	var user model.User

	row := r.DB.QueryRow(`
		SELECT id, name, email, password_hash, role, created_at, updated_at
		FROM users WHERE email = ?
	`, email)
	err := row.Scan(
		&user.ID, &user.Name, &user.Email, &user.PasswordHash,
		&user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	return user, err
}

func (r *UserRepository) GetAll() ([]model.User, error) {
	rows, err := r.DB.Query(`
        SELECT id, name, email, role, created_at, updated_at 
        FROM users 
        ORDER BY created_at DESC
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var user model.User
		err := rows.Scan(
			&user.ID, &user.Name, &user.Email, &user.Role,
			&user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (r *UserRepository) Update(id int64, user model.User) error {
	now := time.Now()

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.PasswordHash), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	_, err = r.DB.Exec(`
        UPDATE users SET 
            name = ?, email = ?, password_hash = ?, role = ?, updated_at = ?
        WHERE id = ?
    `,
		user.Name, user.Email, string(hashedPassword), user.Role, now, id,
	)
	return err
}

func (r *UserRepository) Delete(id int64) error {
	_, err := r.DB.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

// CheckPassword проверяет пароль пользователя
func (r *UserRepository) CheckPassword(email, password string) error {
	user, err := r.GetByEmail(email)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	return err
}
