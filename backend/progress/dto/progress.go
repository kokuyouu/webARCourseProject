package dto

import "webar.local/backend/progress/domain"

type Progress struct {
	Completed []domain.Station `json:"completed"`
}

type Error struct {
	Message string `json:"error"`
}
