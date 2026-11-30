package models

type Account struct {
	ID          int    `json:"id"`
	Owner       string `json:"owner"`
	Balance     int    `json:"balance"`
	Transations string `json:"transactions"`
}
