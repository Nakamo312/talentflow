package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"talentflow/models"
)

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	indexTmpl.Execute(w, nil)
}

func handleApply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseMultipartForm(10 << 20)

	fullName := r.FormValue("full_name")
	email := r.FormValue("email")
	phone := r.FormValue("phone")
	position := r.FormValue("position")

	file, header, err := r.FormFile("cv")
	if err != nil {
		http.Error(w, "CV file required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	result, err := applicantSvc.Submit(r.Context(), fullName, email, phone, position, file, header.Filename)
	if err != nil {
		http.Error(w, "Application processing failed", http.StatusInternalServerError)
		log.Printf("Submit error: %v", err)
		return
	}

	successTmpl.Execute(w, struct {
		Name       string
		StoredName string
		Filename   string
		ID         int
	}{
		Name:       fullName,
		StoredName: result.StoredName,
		Filename:   header.Filename,
		ID:         result.ApplicantID,
	})
}

func handleCVDownload(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/cv/")
	if name == "" {
		http.Error(w, "Missing CV identifier", http.StatusBadRequest)
		return
	}

	reader, err := cvSvc.Download(name)
	if err != nil {
		http.Error(w, fmt.Sprintf("Download failed: %v", err), http.StatusNotFound)
		log.Printf("CV download error: %v", err)
		return
	}
	defer reader.Close()

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	io.Copy(w, reader)
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		loginTmpl.Execute(w, map[string]string{})
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	user, err := models.GetUserByUsername(applicantSvc.DB, username)
	if err != nil {
		loginTmpl.Execute(w, map[string]string{"Error": "Invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		loginTmpl.Execute(w, map[string]string{"Error": "Invalid credentials"})
		return
	}

	createSession(w, &session{
		UserID:   user.ID,
		Username: user.Username,
		IsAdmin:  user.IsAdmin,
	})
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	destroySession(w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func handleAdmin(w http.ResponseWriter, r *http.Request) {
	sess := getSession(r)
	if sess == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if !sess.IsAdmin {
		adminDeniedTmpl.Execute(w, map[string]string{"Username": sess.Username})
		return
	}

	applicants, err := models.ListApplicants(applicantSvc.DB)
	if err != nil {
		http.Error(w, "Failed to load applicants", http.StatusInternalServerError)
		log.Printf("ListApplicants error: %v", err)
		return
	}

	adminDashTmpl.Execute(w, struct {
		Username   string
		Applicants []models.Applicant
	}{
		Username:   sess.Username,
		Applicants: applicants,
	})
}
