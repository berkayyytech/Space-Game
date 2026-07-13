package game

type State struct {
	Player      Player
	Ship        Ship
	Galaxy      Galaxy
	Crew        []CrewMember
	ActiveEvent *Event
}

type CrewMember struct {
	Name   string
	Role   string
	Health float64
	Morale float64
}

type Player struct {
	Name    string
	Credits int
}

type Ship struct {
	Name           string
	Hull           float64
	MaxHull        float64
	Fuel           float64
	MaxFuel        float64
	OxygenReserves float64
	ReactorStatus  string
	Cargo          Inventory
}

type Galaxy struct {
	CurrentSystem string
	CurrentPlanet string
	CurrentSector Sector
}

func NewState() *State {
	inv := NewInventory(50)
	inv.AddItem(ItemMedkit, 2)
	inv.AddItem(ItemScrapMetal, 5)

	return &State{
		Player: Player{
			Name:    "Commander",
			Credits: 1000,
		},
		Ship: Ship{
			Name:           "ISS Horizon",
			Hull:           100.0,
			MaxHull:        100.0,
			Fuel:           100.0,
			MaxFuel:        100.0,
			OxygenReserves: 87.0,
			ReactorStatus:  "Stable",
			Cargo:          inv,
		},
		Galaxy: Galaxy{
			CurrentSystem: "Helios Expanse Quarantine Zone",
			CurrentPlanet: "Deep Space",
			CurrentSector: GenerateSector("Helios Alpha"),
		},
		Crew: []CrewMember{
			{Name: "Elena Rostova", Role: "Pilot", Health: 100, Morale: 85},
			{Name: "Marcus Vance", Role: "Engineer", Health: 100, Morale: 92},
			{Name: "Dr. Aris Thorne", Role: "Medic", Health: 100, Morale: 78},
		},
	}
}
