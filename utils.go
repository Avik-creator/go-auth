package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	return string(bytes), err
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func generateToken(length int) string {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		log.Fatalf("Failed to generate token : %v", err)
	}
	return base64.URLEncoding.EncodeToString(bytes)

}

func Authorize(r *http.Request) error {
	username := r.FormValue("username")
	user, ok := users[username]
	if !ok {
		return errors.New("user not found")
	}
	st, err := r.Cookie("session_token")
	if err != nil || st.Value == "" || st.Value != user.SessionToken {
		return errors.New("invalid Session Token")
	}
	csrf_token_cookie := r.Header.Get("X-CSRF-Token")
	if csrf_token_cookie == "" || csrf_token_cookie != user.CSRFToken {
		return errors.New("invalid CSRF Token")
	}

		return nil

}
