package service

import (
	"calculator/internal/model"
	"errors"
)

var DivideByZero = errors.New("Cannot Divide By Zero")

func Calculate(num1 float64, num2 float64, op string) (model.Response, error) {
	var payload model.Response

	var answer float64
	switch op {
	case "+":
		answer = num1 + num2
	case "-":
		answer = num1 - num2

	case "*":
		answer = num1 * num2
	case "/":
		if num2 == 0.0 {
			return payload, DivideByZero
		} else {
			answer = num1 / num2

		}

	default:
		return payload, errors.New("Invalid operator")

	}
	payload = model.Response{
		Operand1:  num1,
		Operand2:  num2,
		Operation: op,
		Answer:    answer,
	}
	return payload, nil
}
