package game

type State struct {
	Player      Player
	Ship        Ship
	Galaxy      Galaxy
	ActiveEvent *Event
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
}

type Galaxy struct {
	CurrentSystem string
	CurrentPlanet string
	CurrentSector Sector
}

func NewState() *State {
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
		},
		Galaxy: Galaxy{
			CurrentSystem: "Helios Expanse Quarantine Zone",
			CurrentPlanet: "Deep Space",
			CurrentSector: GenerateSector("Helios Alpha"),
		},
	}
}
