package matches

import (
	"time"
	"uuid"
)

type MatchStatus string

const (
	MatchStatusCompleted MatchStatus = "completed"
	MatchStatusAbandoned MatchStatus = "abandoned"
)

type Match struct {
	Id              uuid.UUID
	GameId          string
	ExternalMatchId string
	GameVersion     string
	StartedAt       time.Time
	EndedAt         *time.Time
	Status          MatchStatus
	ContentDigest   []byte
}
