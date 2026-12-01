package domain

import "slices"

type PlayerID string
type Station string

const (
	Power  Station = "power"
	Signal Station = "signal"
	Router Station = "router"
	Memory Station = "memory"
	Core   Station = "core"
)

var route = [...]Station{Power, Signal, Router, Memory, Core}

func (s Station) Valid() bool {
	return slices.Contains(route[:], s)
}

type Progress struct {
	Completed []Station
}

func FromCompleted(values []string) Progress {
	progress := Progress{Completed: make([]Station, 0, len(route))}
	for _, station := range route {
		if slices.Contains(values, string(station)) {
			progress.Completed = append(progress.Completed, station)
		}
	}
	return progress
}
