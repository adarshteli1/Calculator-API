package main

import (
	"calculator/internal/model"
	"calculator/internal/service"
	"encoding/json"
	"errors"
	"net/http"
)

func (app *application) calculater(w http.ResponseWriter, r *http.Request) {
	var payload model.Request

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		app.badrequest(w, r, err.Error())
		return
	}
	res, err := service.Calculate(payload.Operand1, payload.Operand2, payload.Operation)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrDivideByZero):
			app.badrequest(w, r, err.Error())
		default:
			app.internalServerErr(w, r, err.Error())
		}
		return
	}

	if err := jsonResponse(w, http.StatusOK, res); err != nil {
		app.internalServerErr(w, r, err.Error())
		return
	}
}
