package main

import (
	"encoding/json"
	"log"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)


func RegisterUserHandler(w http.ResponseWriter, r *http.Request) {

	var req RegisterRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		err_msg := MakeErrorMessage("Error occured while decoding Register user handler request json", err)
		log.Fatal(err_msg)
		WriteJSON(w, 400, "invalid request json", nil)
	}

	hash, hashingErr := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if hashingErr != nil {
		err_msg := MakeErrorMessage("Error occured while hashing user password", err)
		log.Fatal(err_msg)
		WriteJSON(w, 500, "failed to create user", nil)
	}

	query := `
	INSERT INTO users (username, email, password_hash) 
	VALUES ($1, $2, $3)
	`
	_, dbExecErr := DB.Exec(query, req.Username, req.Email, string(hash))
	if dbExecErr != nil {
		err_msg := MakeErrorMessage("Error occured while inserting into user table", err)
		log.Fatal(err_msg)
		WriteJSON(w, 500, "failed to create user", nil)
	}

	WriteJSON(w, 201, "user created", nil)
}

func LoginUserHandler(w http.ResponseWriter, r *http.Request) {

	var req LoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		err_msg := MakeErrorMessage("Error occured while decoding login user handler request json", err)
		log.Fatal(err_msg)
		WriteJSON(w, 400, "invalid request json", nil)
	}

	var userId int
	var userPasswordHash string

	dbExecErr := DB.QueryRow("select id, password_hash from users where email=$1", req.Email).Scan(&userId, &userPasswordHash)
	if dbExecErr != nil {
		err_msg := MakeErrorMessage("Error occured while fetching user from user table", err)
		log.Fatal(err_msg)
		WriteJSON(w, 404, "no user found", nil)
	}

	hashErr := bcrypt.CompareHashAndPassword([]byte(userPasswordHash), []byte(req.Password))
	if hashErr != nil {
		WriteJSON(w, 401, "invalid credentials", nil)
	}

	token, JWTError := GenerateJWT(userId)
	if JWTError != nil {
		WriteJSON(w, 500, "error occure in generating token", nil)
	}

	WriteJSON(w, 200, "login successful", map[string]string{"token": token})
}

func LogoutUserHandler(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, 200, "LogoutUserHandler successful", nil)
}
