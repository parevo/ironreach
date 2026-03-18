package simulation

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"sort"
	"sync"
	"time"

	"github.com/ironreach/game-server/internal/config"
	"github.com/ironreach/game-server/internal/metrics"
	"github.com/ironreach/game-server/internal/simulation/model"
	"github.com/ironreach/game-server/internal/simulation/spatial"
	"github.com/ironreach/game-server/internal/store"
	"github.com/ironreach/protocol"
)

const (
	baseMoveSpeed       = 155.0
	visionRadius        = 900.0
	mergeCooldown       = 4 * time.Second
	powerupRadius       = 18.0
	powerupRespawnDelay = 12 * time.Second
)

type ClientSink interface {
	Send([]byte) error
	Close() error
}

type Room struct {
	id         string
	cfg        config.Config
	log        *slog.Logger
	store      *store.RedisStore
	metrics    *metrics.Metrics
	rng        *rand.Rand
	grid       *spatial.HashGrid
	players    map[string]*model.Player
	swarms     map[string]*model.Swarm
	sinks      map[string]ClientSink
	tiles      []*model.Tile
	powerups   map[string]*model.Powerup
	tick       uint64
	lastLeader time.Time
	mu         sync.RWMutex
}

func NewRoom(id string, cfg config.Config, log *slog.Logger, redisStore *store.RedisStore, m *metrics.Metrics, seed int64) *Room {
	room := &Room{
		id:       id,
		cfg:      cfg,
		log:      log,
		store:    redisStore,
		metrics:  m,
		rng:      rand.New(rand.NewSource(seed)),
		grid:     spatial.NewHashGrid(160),
		players:  map[string]*model.Player{},
		swarms:   map[string]*model.Swarm{},
		sinks:    map[string]ClientSink{},
		powerups: map[string]*model.Powerup{},
	}
	room.seedTiles()
	room.seedPowerups()
	return room
}

func (r *Room) ID() string {
	return r.id
}

func (r *Room) PlayerCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.players)
}

func (r *Room) seedTiles() {
	for y := 0; y < r.cfg.MapHeight; y++ {
		for x := 0; x < r.cfg.MapWidth; x++ {
			r.tiles = append(r.tiles, &model.Tile{X: x, Y: y})
		}
	}
}

func (r *Room) seedPowerups() {
	for i := 0; i < 18; i++ {
		kind := (i % 3) + 1
		r.powerups[fmt.Sprintf("powerup-%d", i)] = &model.Powerup{
			ID:     fmt.Sprintf("powerup-%d", i),
			Kind:   kind,
			X:      r.rng.Float64() * float64(r.cfg.MapWidth*r.cfg.TileSize),
			Y:      r.rng.Float64() * float64(r.cfg.MapHeight*r.cfg.TileSize),
			Active: true,
		}
	}
}

func (r *Room) AddPlayer(playerID string, nickname string, sink ClientSink) protocol.JoinAccepted {
	r.mu.Lock()
	defer r.mu.Unlock()

	color := uint32(r.rng.Intn(0xffffff))
	player := &model.Player{
		ID:       playerID,
		Nickname: nickname,
		Color:    color,
	}
	swarm := &model.Swarm{
		ID:       playerID + "-core",
		PlayerID: playerID,
		X:        r.rng.Float64() * float64(r.cfg.MapWidth*r.cfg.TileSize),
		Y:        r.rng.Float64() * float64(r.cfg.MapHeight*r.cfg.TileSize),
		Mass:     60,
	}
	player.SwarmIDs = append(player.SwarmIDs, swarm.ID)
	player.LastKnownMass = swarm.Mass
	r.players[playerID] = player
	r.swarms[swarm.ID] = swarm
	r.sinks[playerID] = sink
	r.captureInitialTiles(playerID, swarm.X, swarm.Y)

	r.metrics.ConnectedPlayers.Inc()

	return protocol.JoinAccepted{
		PlayerID:  playerID,
		RoomID:    r.id,
		MapWidth:  uint32(r.cfg.MapWidth),
		MapHeight: uint32(r.cfg.MapHeight),
		TileSize:  uint32(r.cfg.TileSize),
	}
}

func (r *Room) captureInitialTiles(playerID string, x float64, y float64) {
	baseX := int(x / float64(r.cfg.TileSize))
	baseY := int(y / float64(r.cfg.TileSize))
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if tile := r.tileAt(baseX+dx, baseY+dy); tile != nil {
				tile.OwnerID = playerID
				tile.Strength = 10
			}
		}
	}
}

func (r *Room) RemovePlayer(playerID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.removePlayerLocked(playerID)
}

func (r *Room) removePlayerLocked(playerID string) {
	player, ok := r.players[playerID]
	if !ok {
		return
	}
	for _, swarmID := range player.SwarmIDs {
		delete(r.swarms, swarmID)
	}
	delete(r.players, playerID)
	delete(r.sinks, playerID)
	for _, tile := range r.tiles {
		if tile.OwnerID == playerID {
			tile.OwnerID = ""
			tile.Strength = 0
		}
	}
	r.metrics.ConnectedPlayers.Dec()
	r.metrics.PlayerEliminations.Inc()
}

func (r *Room) UpdateInput(playerID string, input protocol.PlayerInput) {
	r.mu.Lock()
	defer r.mu.Unlock()
	player, ok := r.players[playerID]
	if !ok {
		return
	}
	if input.Seq < player.Input.Seq {
		return
	}
	player.Input = model.InputState{
		TargetX: float64(input.TargetX),
		TargetY: float64(input.TargetY),
		Split:   input.Split,
		Seq:     input.Seq,
	}
}

func (r *Room) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second / time.Duration(r.cfg.TickRate))
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			start := time.Now()
			r.step()
			r.metrics.TickDuration.Observe(time.Since(start).Seconds())
		}
	}
}

func (r *Room) step() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.tick++
	now := time.Now()
	r.grid.Reset()
	for _, player := range r.players {
		r.processMovement(now, player)
		if player.Input.Split {
			r.splitLargestSwarm(now, player)
			player.Input.Split = false
		}
	}
	for _, swarm := range r.swarms {
		r.grid.Insert(swarm)
	}

	r.resolvePowerups(now)
	r.resolveTerritory()
	r.applyProduction(now)
	r.resolveCombat(now)
	r.broadcastWorld()
	if now.Sub(r.lastLeader) >= time.Second {
		r.publishLeaderboard(now)
		r.lastLeader = now
	}
}

func (r *Room) processMovement(now time.Time, player *model.Player) {
	speedMultiplier := 1.0
	if player.SpeedBoostUntil.After(now) {
		speedMultiplier = 1.45
	}

	for _, swarmID := range player.SwarmIDs {
		swarm := r.swarms[swarmID]
		if swarm == nil {
			continue
		}
		dx := player.Input.TargetX - swarm.X
		dy := player.Input.TargetY - swarm.Y
		dist := math.Hypot(dx, dy)
		if dist < 1 {
			continue
		}
		speed := baseMoveSpeed * speedMultiplier
		if swarm.IsSplit {
			speed *= 1.15
		}
		speed /= math.Max(1, math.Sqrt(swarm.Mass)/4)
		step := speed / float64(r.cfg.TickRate)
		swarm.X += dx / dist * step
		swarm.Y += dy / dist * step
		swarm.X = clamp(swarm.X, 0, float64(r.cfg.MapWidth*r.cfg.TileSize))
		swarm.Y = clamp(swarm.Y, 0, float64(r.cfg.MapHeight*r.cfg.TileSize))
		swarm.LastMoved = now
	}
}

func (r *Room) splitLargestSwarm(now time.Time, player *model.Player) {
	if len(player.SwarmIDs) >= 2 {
		return
	}
	var selected *model.Swarm
	for _, swarmID := range player.SwarmIDs {
		swarm := r.swarms[swarmID]
		if swarm != nil && (selected == nil || swarm.Mass > selected.Mass) {
			selected = swarm
		}
	}
	if selected == nil || selected.Mass < 40 {
		return
	}
	mass := selected.Mass / 2
	selected.Mass = mass
	child := &model.Swarm{
		ID:       fmt.Sprintf("%s-split-%d", player.ID, r.tick),
		PlayerID: player.ID,
		X:        clamp(selected.X+30, 0, float64(r.cfg.MapWidth*r.cfg.TileSize)),
		Y:        clamp(selected.Y+30, 0, float64(r.cfg.MapHeight*r.cfg.TileSize)),
		Mass:     mass,
		IsSplit:  true,
		MergeAt:  now.Add(mergeCooldown),
	}
	selected.IsSplit = true
	selected.MergeAt = now.Add(mergeCooldown)
	r.swarms[child.ID] = child
	player.SwarmIDs = append(player.SwarmIDs, child.ID)
}

func (r *Room) resolvePowerups(now time.Time) {
	for _, swarm := range r.swarms {
		player := r.players[swarm.PlayerID]
		if player == nil {
			continue
		}
		for _, powerup := range r.powerups {
			if powerup.Active {
				if distance(swarm.X, swarm.Y, powerup.X, powerup.Y) <= massRadius(swarm.Mass)+powerupRadius {
					powerup.Active = false
					powerup.RespawnAt = now.Add(powerupRespawnDelay)
					switch powerup.Kind {
					case model.PowerupMass:
						swarm.Mass += 24
					case model.PowerupSpeed:
						player.SpeedBoostUntil = now.Add(8 * time.Second)
					case model.PowerupProduction:
						player.ProductionBoostUntil = now.Add(10 * time.Second)
					}
				}
				continue
			}
			if now.After(powerup.RespawnAt) {
				powerup.Active = true
				powerup.X = r.rng.Float64() * float64(r.cfg.MapWidth*r.cfg.TileSize)
				powerup.Y = r.rng.Float64() * float64(r.cfg.MapHeight*r.cfg.TileSize)
			}
		}
	}
}

func (r *Room) resolveTerritory() {
	for _, swarm := range r.swarms {
		tileX := int(swarm.X / float64(r.cfg.TileSize))
		tileY := int(swarm.Y / float64(r.cfg.TileSize))
		tile := r.tileAt(tileX, tileY)
		if tile == nil || swarm.Mass < 6 {
			continue
		}
		commit := math.Min(0.8, swarm.Mass*0.015)
		if tile.OwnerID == "" || tile.OwnerID == swarm.PlayerID {
			tile.OwnerID = swarm.PlayerID
			tile.Strength = clamp(tile.Strength+commit, 0, 30)
			swarm.Mass -= commit * 0.2
			continue
		}
		tile.Strength -= commit
		swarm.Mass -= commit * 0.35
		if tile.Strength <= 0 {
			tile.OwnerID = swarm.PlayerID
			tile.Strength = 6
		}
	}
}

func (r *Room) applyProduction(now time.Time) {
	tileCounts := map[string]int{}
	for _, tile := range r.tiles {
		if tile.OwnerID != "" {
			tileCounts[tile.OwnerID]++
		}
	}

	for playerID, player := range r.players {
		multiplier := 1.0
		if player.ProductionBoostUntil.After(now) {
			multiplier = 1.75
		}
		income := float64(tileCounts[playerID]) * 0.09 * multiplier
		if income <= 0 {
			continue
		}
		var target *model.Swarm
		for _, swarmID := range player.SwarmIDs {
			swarm := r.swarms[swarmID]
			if swarm != nil && (target == nil || swarm.Mass > target.Mass) {
				target = swarm
			}
		}
		if target != nil {
			target.Mass += income / float64(r.cfg.TickRate)
		}
	}
}

func (r *Room) resolveCombat(now time.Time) {
	checked := map[string]map[string]bool{}
	for _, swarm := range r.swarms {
		neighbors := r.grid.Query(swarm.X, swarm.Y, visionRadius/4)
		for _, other := range neighbors {
			if swarm.ID == other.ID {
				continue
			}
			if checked[swarm.ID] == nil {
				checked[swarm.ID] = map[string]bool{}
			}
			if checked[swarm.ID][other.ID] {
				continue
			}
			checked[swarm.ID][other.ID] = true
			if checked[other.ID] == nil {
				checked[other.ID] = map[string]bool{}
			}
			checked[other.ID][swarm.ID] = true

			if distance(swarm.X, swarm.Y, other.X, other.Y) > massRadius(swarm.Mass)+massRadius(other.Mass) {
				continue
			}

			if swarm.PlayerID == other.PlayerID {
				if swarm.MergeAt.Before(now) && other.MergeAt.Before(now) {
					swarm.Mass += other.Mass
					r.deleteSwarm(other.PlayerID, other.ID)
				}
				continue
			}

			if swarm.Mass >= other.Mass*1.25 {
				swarm.Mass += other.Mass * 0.95
				r.deleteSwarm(other.PlayerID, other.ID)
				continue
			}
			if other.Mass >= swarm.Mass*1.25 {
				other.Mass += swarm.Mass * 0.95
				r.deleteSwarm(swarm.PlayerID, swarm.ID)
				break
			}

			damage := math.Min(swarm.Mass, other.Mass) * 0.18
			swarm.Mass -= damage
			other.Mass -= damage
			if swarm.Mass <= 5 {
				r.deleteSwarm(swarm.PlayerID, swarm.ID)
				break
			}
			if other.Mass <= 5 {
				r.deleteSwarm(other.PlayerID, other.ID)
			}
		}
	}
}

func (r *Room) deleteSwarm(playerID string, swarmID string) {
	delete(r.swarms, swarmID)
	player := r.players[playerID]
	if player == nil {
		return
	}
	next := player.SwarmIDs[:0]
	for _, id := range player.SwarmIDs {
		if id != swarmID {
			next = append(next, id)
		}
	}
	player.SwarmIDs = next
	if len(player.SwarmIDs) == 0 {
		r.removePlayerLocked(playerID)
	}
}

func (r *Room) broadcastWorld() {
	rankings := r.computeRankings()
	for playerID, sink := range r.sinks {
		player := r.players[playerID]
		if player == nil {
			continue
		}
		cx, cy := r.playerCenter(player)
		update := protocol.WorldUpdate{
			Tick:      r.tick,
			TotalMass: float32(r.playerMass(player)),
			CameraX:   float32(cx),
			CameraY:   float32(cy),
		}
		for _, swarm := range r.swarms {
			if distance(cx, cy, swarm.X, swarm.Y) > visionRadius {
				continue
			}
			p := r.players[swarm.PlayerID]
			if p == nil {
				continue
			}
			update.Players = append(update.Players, protocol.PlayerState{
				ID:       swarm.ID,
				Nickname: p.Nickname,
				X:        float32(swarm.X),
				Y:        float32(swarm.Y),
				Mass:     float32(swarm.Mass),
				Color:    p.Color,
				IsSelf:   swarm.PlayerID == playerID,
				IsSplit:  swarm.IsSplit,
			})
		}
		for _, tile := range r.tiles {
			tileCenterX := float64(tile.X*r.cfg.TileSize + r.cfg.TileSize/2)
			tileCenterY := float64(tile.Y*r.cfg.TileSize + r.cfg.TileSize/2)
			if distance(cx, cy, tileCenterX, tileCenterY) > visionRadius {
				continue
			}
			update.Territory = append(update.Territory, protocol.TerritoryTile{
				X:        uint32(tile.X),
				Y:        uint32(tile.Y),
				OwnerID:  tile.OwnerID,
				Strength: float32(tile.Strength),
			})
		}
		for _, powerup := range r.powerups {
			if !powerup.Active || distance(cx, cy, powerup.X, powerup.Y) > visionRadius {
				continue
			}
			update.Powerups = append(update.Powerups, protocol.PowerupState{
				ID:   powerup.ID,
				Kind: uint32(powerup.Kind),
				X:    float32(powerup.X),
				Y:    float32(powerup.Y),
			})
		}
		if err := sink.Send(protocol.EncodeServerMessage(protocol.ServerMessage{WorldUpdate: &update})); err != nil {
			r.log.Warn("send world update failed", "player_id", playerID, "error", err)
		} else {
			r.metrics.WorldBroadcasts.Inc()
		}

		leaderboard := protocol.LeaderboardUpdate{}
		for idx, entry := range rankings {
			if idx >= 10 {
				break
			}
			leaderboard.Entries = append(leaderboard.Entries, protocol.LeaderboardEntry{
				PlayerID: entry.PlayerID,
				Nickname: entry.Nickname,
				Mass:     float32(entry.Mass),
				Rank:     uint32(idx + 1),
			})
		}
		_ = sink.Send(protocol.EncodeServerMessage(protocol.ServerMessage{Leaderboard: &leaderboard}))
	}
}

func (r *Room) publishLeaderboard(_ time.Time) {
	rankings := r.computeRankings()
	entries := make([]store.LeaderboardEntry, 0, len(rankings))
	for _, entry := range rankings {
		entries = append(entries, store.LeaderboardEntry{
			PlayerID: entry.PlayerID,
			Nickname: entry.Nickname,
			Mass:     entry.Mass,
		})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = r.store.PublishLeaderboard(ctx, entries)
}

type ranking struct {
	PlayerID string
	Nickname string
	Mass     float64
}

func (r *Room) computeRankings() []ranking {
	entries := make([]ranking, 0, len(r.players))
	for _, player := range r.players {
		entries = append(entries, ranking{
			PlayerID: player.ID,
			Nickname: player.Nickname,
			Mass:     r.playerMass(player),
		})
	}
	sort.Slice(entries, func(i int, j int) bool {
		return entries[i].Mass > entries[j].Mass
	})
	return entries
}

func (r *Room) playerMass(player *model.Player) float64 {
	total := 0.0
	for _, swarmID := range player.SwarmIDs {
		if swarm := r.swarms[swarmID]; swarm != nil {
			total += swarm.Mass
		}
	}
	return total
}

func (r *Room) playerCenter(player *model.Player) (float64, float64) {
	if len(player.SwarmIDs) == 0 {
		return 0, 0
	}
	sumX := 0.0
	sumY := 0.0
	for _, swarmID := range player.SwarmIDs {
		if swarm := r.swarms[swarmID]; swarm != nil {
			sumX += swarm.X
			sumY += swarm.Y
		}
	}
	return sumX / float64(len(player.SwarmIDs)), sumY / float64(len(player.SwarmIDs))
}

func (r *Room) tileAt(x int, y int) *model.Tile {
	if x < 0 || y < 0 || x >= r.cfg.MapWidth || y >= r.cfg.MapHeight {
		return nil
	}
	return r.tiles[y*r.cfg.MapWidth+x]
}

func massRadius(mass float64) float64 {
	return 8 + math.Sqrt(math.Max(mass, 1))*2.6
}

func distance(ax float64, ay float64, bx float64, by float64) float64 {
	return math.Hypot(ax-bx, ay-by)
}

func clamp(value float64, min float64, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
