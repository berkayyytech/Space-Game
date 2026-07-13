package game

import (
	"fmt"
	"math/rand"
)

type Event struct {
	Title       string
	Description string
	Options     []EventOption
}

type EventOption struct {
	Text   string
	Effect func(*State) string
}

func GenerateRandomEvent() Event {
	events := []Event{
		{
			Title:       "DERELICT FREIGHTER",
			Description: "Sensors pick up a drifting freighter. Its transponder is dead, but faint power signatures remain in the cargo bay.",
			Options: []EventOption{
				{
					Text: "Send a salvage drone (Costs 5 Fuel)",
					Effect: func(s *State) string {
						if s.Ship.Fuel >= 5 {
							s.Ship.Fuel -= 5
							scrapFound := rand.Intn(4) + 1
							s.Ship.Cargo.AddItem(ItemScrapMetal, scrapFound)
							return fmt.Sprintf("Drone recovered %d Scrap Metal.", scrapFound)
						}
						return "Not enough fuel for drone operation."
					},
				},
				{
					Text: "Ignore it and maintain heading",
					Effect: func(s *State) string {
						return "Ignored the freighter. Safe, but unprofitable."
					},
				},
			},
		},
		{
			Title:       "MICROMETEOROID STORM",
			Description: "Warning: Approaching a dense field of high-velocity micrometeoroids. Evasive maneuvers required.",
			Options: []EventOption{
				{
					Text: "Full evasive maneuvers (Costs 15 Fuel)",
					Effect: func(s *State) string {
						if s.Ship.Fuel >= 15 {
							s.Ship.Fuel -= 15
							return "Successfully navigated the storm unharmed."
						}
						s.Ship.Hull -= 15
						return "Insufficient fuel for evasion. Hull took damage!"
					},
				},
				{
					Text: "Brace for impact",
					Effect: func(s *State) string {
						damage := rand.Float64()*10 + 5
						s.Ship.Hull -= damage
						return "Ship sustained hull damage from debris."
					},
				},
			},
		},
	}

	return events[rand.Intn(len(events))]
}
