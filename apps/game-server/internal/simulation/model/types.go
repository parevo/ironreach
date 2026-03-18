package model

import "time"

const (
	PowerupMass       = 1
	PowerupSpeed      = 2
	PowerupProduction = 3
)

type InputState struct {
	TargetX float64
	TargetY float64
	Split   bool
	Seq     uint32
}

type Player struct {
	ID                   string
	Nickname             string
	Color                uint32
	Input                InputState
	SwarmIDs             []string
	SpeedBoostUntil      time.Time
	ProductionBoostUntil time.Time
	LastKnownMass        float64
}

type Swarm struct {
	ID        string
	PlayerID  string
	X         float64
	Y         float64
	Mass      float64
	IsSplit   bool
	MergeAt   time.Time
	LastMoved time.Time
}

type Tile struct {
	X        int
	Y        int
	OwnerID  string
	Strength float64
}

type Powerup struct {
	ID        string
	Kind      int
	X         float64
	Y         float64
	Active    bool
	RespawnAt time.Time
}
