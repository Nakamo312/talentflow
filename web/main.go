package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"

	"talentflow/config"
	"talentflow/services"
)

var (
	applicantSvc *services.ApplicantService
	cvSvc        *services.CVService
)

func main() {
	cfg := config.Load()

	services.InitFTP(cfg.FTPAddr, cfg.FTPUser, cfg.FTPPass)

	var (
		db  *sql.DB
		err error
	)

	for i := 0; i < 30; i++ {
		db, err = sql.Open("postgres", cfg.PostgresDSN)
		if err == nil {
			err = db.Ping()
		}
		if err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})

	applicantSvc = &services.ApplicantService{DB: db, Redis: rdb}
	cvSvc = &services.CVService{}

	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/apply", handleApply)
	http.HandleFunc("/cv/", handleCVDownload)
	http.HandleFunc("/admin", handleAdmin)
	http.HandleFunc("/login", handleLogin)
	http.HandleFunc("/logout", handleLogout)

	log.Fatal(http.ListenAndServe(cfg.ListenAddr, nil))
}
