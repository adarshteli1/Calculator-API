package main

import (
	"encoding/json"
	"net/http"
)

func writeJson(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}

func writeJsonError(w http.ResponseWriter, status int, message string) error {
	type envelop struct {
		Error string `json:"error"`
	}
	return writeJson(w, status, &envelop{Error: message})
}

func jsonResponse(w http.ResponseWriter, status int, data any) error {
	type envelop struct {
		Data any `json:"data"`
	}
	return writeJson(w, status, &envelop{Data: data})
}

func (app *application) badrequest(w http.ResponseWriter, r *http.Request, err string) {
	writeJsonError(w, http.StatusBadRequest, err)
}

func (app *application) internalServerErr(w http.ResponseWriter, r *http.Request, err string) {
	writeJsonError(w, http.StatusInternalServerError, err)
}
