package spatial

import (
	"fmt"
	"math"

	"github.com/ironreach/game-server/internal/simulation/model"
)

type HashGrid struct {
	cellSize float64
	cells    map[string][]*model.Swarm
}

func NewHashGrid(cellSize float64) *HashGrid {
	return &HashGrid{
		cellSize: cellSize,
		cells:    map[string][]*model.Swarm{},
	}
}

func (g *HashGrid) Reset() {
	g.cells = map[string][]*model.Swarm{}
}

func (g *HashGrid) Insert(swarm *model.Swarm) {
	key := g.keyFor(swarm.X, swarm.Y)
	g.cells[key] = append(g.cells[key], swarm)
}

func (g *HashGrid) Query(x float64, y float64, radius float64) []*model.Swarm {
	minX := int(math.Floor((x - radius) / g.cellSize))
	maxX := int(math.Floor((x + radius) / g.cellSize))
	minY := int(math.Floor((y - radius) / g.cellSize))
	maxY := int(math.Floor((y + radius) / g.cellSize))

	result := make([]*model.Swarm, 0, 16)
	for gx := minX; gx <= maxX; gx++ {
		for gy := minY; gy <= maxY; gy++ {
			key := fmt.Sprintf("%d:%d", gx, gy)
			result = append(result, g.cells[key]...)
		}
	}
	return result
}

func (g *HashGrid) keyFor(x float64, y float64) string {
	return fmt.Sprintf("%d:%d", int(math.Floor(x/g.cellSize)), int(math.Floor(y/g.cellSize)))
}
