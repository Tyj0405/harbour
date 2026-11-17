package models

type OneTimeCodeEmailContext struct {
	Username     string
	Code         string
	ValidMinutes uint32
	Reason       string
}
