package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"talentflow/models"
)

type ApplicantService struct {
	DB    *sql.DB
	Redis *redis.Client
}

type SubmitResult struct {
	ApplicantID int
	StoredName  string
}

func (s *ApplicantService) Submit(ctx context.Context, fullName, email, phone, position string, file io.Reader, originalFilename string) (*SubmitResult, error) {
	cvUUID := uuid.New()
	ext := filepath.Ext(originalFilename)
	storedName := cvUUID.String() + ext

	conn, err := ftpConnect()
	if err != nil {
		return nil, fmt.Errorf("ftp connect: %w", err)
	}
	defer closeFTPLater(conn)

	if err := conn.Stor(storedName, file); err != nil {
		return nil, fmt.Errorf("ftp stor: %w", err)
	}

	applicant := &models.Applicant{
		FullName:   fullName,
		Email:      email,
		Phone:      phone,
		Position:   position,
		CVFilename: storedName,
		CVUUID:     cvUUID,
	}
	id, err := models.CreateApplicant(s.DB, applicant)
	if err != nil {
		return nil, fmt.Errorf("db insert: %w", err)
	}

	job, _ := json.Marshal(map[string]any{
		"user_id":  id,
		"filename": storedName,
		"cv_uuid":  cvUUID.String(),
	})
	s.Redis.RPush(ctx, "jobs", job)

	return &SubmitResult{ApplicantID: id, StoredName: cvUUID.String() + ".pdf"}, nil
}
