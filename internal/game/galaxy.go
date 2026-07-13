package game

import (
	"fmt"
	"math/rand"
)

type EntityType int

const (
	EntityEmpty EntityType = iota
	EntityPlanet
	EntityStation
	EntityAnomaly
	EntityPlayer
)

type SectorEntity struct {
	Type EntityType
	Name string
	X    int
	Y    int
}

type Sector struct {
	Name     string
	Entities []SectorEntity
	Width    int
	Height   int
}

func GenerateSector(name string) Sector {
	s := Sector{
		Name:   name,
		Width:  30,
		Height: 15,
	}

	// Player always starts near center for now
	s.Entities = append(s.Entities, SectorEntity{
		Type: EntityPlayer,
		Name: "ISS Horizon",
		X:    s.Width / 2,
		Y:    s.Height / 2,
	})

	// Add random planets
	numPlanets := rand.Intn(3) + 1
	for i := 0; i < numPlanets; i++ {
		s.Entities = append(s.Entities, SectorEntity{
			Type: EntityPlanet,
			Name: fmt.Sprintf("Planet %d", i+1),
			X:    rand.Intn(s.Width),
			Y:    rand.Intn(s.Height),
		})
	}

	// Add station
	if rand.Float64() > 0.5 {
		s.Entities = append(s.Entities, SectorEntity{
			Type: EntityStation,
			Name: "Abandoned Outpost",
			X:    rand.Intn(s.Width),
			Y:    rand.Intn(s.Height),
		})
	}

	// Add anomalies
	numAnomalies := rand.Intn(4)
	for i := 0; i < numAnomalies; i++ {
		s.Entities = append(s.Entities, SectorEntity{
			Type: EntityAnomaly,
			Name: "Unknown Signal",
			X:    rand.Intn(s.Width),
			Y:    rand.Intn(s.Height),
		})
	}

	return s
}

// RenderMap creates an ASCII representation of the sector
func (s Sector) RenderMap(cursorX, cursorY int) string {
	grid := make([][]rune, s.Height)
	for y := 0; y < s.Height; y++ {
		grid[y] = make([]rune, s.Width)
		for x := 0; x < s.Width; x++ {
			grid[y][x] = '.' // Background space
		}
	}

	// Random stars for flavor
	for i := 0; i < (s.Width*s.Height)/15; i++ {
		rx, ry := rand.Intn(s.Width), rand.Intn(s.Height)
		grid[ry][rx] = '*'
	}

	for _, e := range s.Entities {
		if e.X >= 0 && e.X < s.Width && e.Y >= 0 && e.Y < s.Height {
			var symbol rune
			switch e.Type {
			case EntityPlayer:
				symbol = '@'
			case EntityPlanet:
				symbol = 'O'
			case EntityStation:
				symbol = '#'
			case EntityAnomaly:
				symbol = '?'
			}
			grid[e.Y][e.X] = symbol
		}
	}

	var out string
	for y := 0; y < s.Height; y++ {
		for x := 0; x < s.Width; x++ {
			if x == cursorX && y == cursorY {
				// We can't do rich lipgloss styling easily inside a rune grid,
				// so we'll wrap the cursor character in brackets later or use a different char
				if grid[y][x] == '.' || grid[y][x] == '*' {
					out += "[ ]"
				} else {
					out += "[" + string(grid[y][x]) + "]"
				}
			} else {
				out += " " + string(grid[y][x]) + " "
			}
		}
		out += "\n"
	}
	return out
}

func (s *Sector) MovePlayer(x, y int) {
	for i := range s.Entities {
		if s.Entities[i].Type == EntityPlayer {
			s.Entities[i].X = x
			s.Entities[i].Y = y
			return
		}
	}
}

func (s *Sector) GetEntityAt(x, y int) *SectorEntity {
	for i := range s.Entities {
		if s.Entities[i].X == x && s.Entities[i].Y == y && s.Entities[i].Type != EntityPlayer {
			return &s.Entities[i]
		}
	}
	return nil
}
