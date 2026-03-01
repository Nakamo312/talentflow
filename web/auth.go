package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
)

type session struct {
	UserID   int
	Username string
	IsAdmin  bool
}

var sessions sync.Map

func generateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func createSession(w http.ResponseWriter, s *session) {
	token := generateToken()
	sessions.Store(token, s)
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
	})
}

func getSession(r *http.Request) *session {
	cookie, err := r.Cookie("session")
	if err != nil {
		return nil
	}
	val, ok := sessions.Load(cookie.Value)
	if !ok {
		return nil
	}
	return val.(*session)
}

func destroySession(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return
	}
	sessions.Delete(cookie.Value)
	http.SetCookie(w, &http.Cookie{
		Name:   "session",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
}
