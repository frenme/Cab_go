package zone

var Areas = []string{"Center", "North", "South", "Station", "Airport"}

var Notes = map[string]string{
	"Center":  "Main square and the old streets",
	"North":   "The hill and the quiet blocks",
	"South":   "River road and the market",
	"Station": "Trains and the taxi rank",
	"Airport": "The terminal road",
}

func Known(area string) bool {
	for _, item := range Areas {
		if item == area {
			return true
		}
	}
	return false
}
