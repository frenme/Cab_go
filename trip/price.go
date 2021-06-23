package trip

import "errors"

var AreaNotes = map[string]string{
	"Center":  "Main square and the old streets",
	"North":   "The hill and the quiet blocks",
	"South":   "River road and the market",
	"Station": "Trains and the taxi rank",
	"Airport": "The terminal road",
}

var fareTable = map[string]int{
	"Airport|Center":  22,
	"Airport|North":   26,
	"Airport|South":   18,
	"Airport|Station": 16,
	"Center|North":    8,
	"Center|South":    8,
	"Center|Station":  6,
	"North|South":     12,
	"North|Station":   10,
	"South|Station":   10,
}

func Quote(from, to string) (int, error) {
	if !knownArea(from) || !knownArea(to) {
		return 0, errors.New("bad area")
	}
	if from == to {
		return 0, errors.New("same place")
	}
	left, right := from, to
	if right < left {
		left, right = right, left
	}
	fare, ok := fareTable[left+"|"+right]
	if !ok {
		return 0, errors.New("bad area")
	}
	return fare, nil
}
