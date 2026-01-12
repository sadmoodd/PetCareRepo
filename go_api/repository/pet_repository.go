package repository

import (
	"database/sql"
	"time"

	"go-api/model"
)

type PetRepository struct {
	DB *sql.DB
}

func (r *PetRepository) Store(pet model.Pet) (int64, error) {
	now := time.Now()
	result, err := r.DB.Exec(`
        INSERT INTO pets (
            owner_id, name, type, breed, sex, birth_date, weight_kg, created_at, updated_at
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
    `,
		pet.OwnerID,
		pet.Name,
		pet.Type,
		pet.Breed,
		pet.Sex,
		pet.BirthDate,
		pet.WeightKg,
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

func (r *PetRepository) GetByID(id int64) (model.Pet, error) {
	var pet model.Pet
	row := r.DB.QueryRow("SELECT id, owner_id, name, type, breed, sex, birth_date, weight_kg, created_at, updated_at FROM pets WHERE id = ?", id)
	err := row.Scan(&pet.ID, &pet.OwnerID, &pet.Name, &pet.Type, &pet.Breed, &pet.Sex, &pet.BirthDate, &pet.WeightKg, &pet.CreatedAt, &pet.UpdatedAt)
	return pet, err
}

func (r *PetRepository) GetAll() ([]model.Pet, error) {
	rows, err := r.DB.Query(`
		SELECT * FROM pets
		ORDER BY created_at DESC
	`)

	if err != nil {
		return nil, err
	}

	var pets []model.Pet

	for rows.Next() {
		var pet model.Pet
		err := rows.Scan(
			&pet.ID,
			&pet.OwnerID,
			&pet.Name,
			&pet.Type,
			&pet.Breed,
			&pet.Sex,
			&pet.BirthDate,
			&pet.WeightKg,
			&pet.CreatedAt,
			&pet.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		pets = append(pets, pet)
	}

	return pets, nil
}

func (r *PetRepository) Update(id int64, pet model.Pet) error {
	_, err := r.DB.Exec(`
		UPDATE pets SET
		name = ?, type = ?, breed = ?, sex = ?,
            birth_date = ?, weight_kg = ?, updated_at = NOW()
        WHERE id = ?
    `,
		pet.Name,
		pet.Type,
		pet.Breed,
		pet.Sex,
		pet.BirthDate,
		pet.WeightKg,
		id,
	)
	return err
}

func (r *PetRepository) Delete(id int64) error {
	_, err := r.DB.Exec("DELETE FROM pets WHERE id = ?", id)
	return err
}
