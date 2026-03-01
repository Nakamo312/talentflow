package services

import (
	"fmt"
	"io"
)

type CVService struct{}

func (s *CVService) Download(name string) (io.ReadCloser, error) {
	conn, err := ftpConnect()
	if err != nil {
		return nil, fmt.Errorf("ftp connect: %w", err)
	}
	defer closeFTPLater(conn)

	resp, err := conn.Retr(name)
	if err != nil {
		return nil, fmt.Errorf("ftp retr: %w", err)
	}
	return resp, nil
}
