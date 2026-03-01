package services

import (
	"time"

	"github.com/jlaffaye/ftp"
)

var (
	ftpAddr string
	ftpUser string
	ftpPass string
)

func InitFTP(addr, user, pass_ string) {
	ftpAddr = addr
	ftpUser = user
	ftpPass = pass_
}

func ftpConnect() (*ftp.ServerConn, error) {
	conn, err := ftp.Dial(ftpAddr, ftp.DialWithTimeout(5*time.Second))
	if err != nil {
		return nil, err
	}
	if err := conn.Login(ftpUser, ftpPass); err != nil {
		conn.Quit()
		return nil, err
	}
	return conn, nil
}

func closeFTPLater(conn *ftp.ServerConn) {
	go func() {
		time.Sleep(5 * time.Second)
		conn.Quit()
	}()
}
