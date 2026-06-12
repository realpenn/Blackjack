package store

import (
	"errors"
	"time"

	"blackjack-bot/internal/blackjack"
)

var ErrNotFound = errors.New("not found")

type ActiveGame struct {
	Game             *blackjack.Game
	WaitingMessageID int
	ActionDeadline   time.Time
}

type RechargeCode struct {
	Code      string
	Amount    int64
	MaxUses   int
	UsedCount int
	ExpiresAt *time.Time
	CreatedBy int64
	Status    string
}
