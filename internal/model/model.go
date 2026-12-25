package model

type Request struct {
	Operand1  float64 `json:"operand1"`
	Operand2  float64 `json:"operand2"`
	Operation string  `json:"operation"`
}
type Response struct {
	Operand1  float64 `json:"operand1"`
	Operand2  float64 `json:"operand2"`
	Operation string  `json:"operation"`
	Answer    float64 `json:"answer"`
}
