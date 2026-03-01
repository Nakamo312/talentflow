package models

import (
	"database/sql"

	"github.com/google/uuid"
)

type Applicant struct {
	ID         int
	FullName   string
	Email      string
	Phone      string
	Position   string
	CVFilename string
	CVUUID     uuid.UUID
}

func CreateApplicant(db *sql.DB, a *Applicant) (int, error) {
	var id int
	err := db.QueryRow(
		`INSERT INTO applicants (full_name, email, phone, position, cv_filename, cv_uuid)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		a.FullName, a.Email, a.Phone, a.Position, a.CVFilename, a.CVUUID,
	).Scan(&id)
	return id, err
}

func ListApplicants(db *sql.DB) ([]Applicant, error) {
	rows, err := db.Query(
		`SELECT id, full_name, email, phone, position, cv_filename, cv_uuid FROM applicants ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var applicants []Applicant
	for rows.Next() {
		var a Applicant
		if err := rows.Scan(&a.ID, &a.FullName, &a.Email, &a.Phone, &a.Position, &a.CVFilename, &a.CVUUID); err != nil {
			return nil, err
		}
		applicants = append(applicants, a)
	}
	return applicants, rows.Err()
}
