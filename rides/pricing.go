package rides

import (
	"taxi/platform"
	"taxi/zone"
)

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
	if !zone.Known(from) || !zone.Known(to) {
		return 0, platform.Bad("bad area")
	}
	if from == to {
		return 0, platform.Bad("same place")
	}
	left, right := from, to
	if right < left {
		left, right = right, left
	}
	fare, ok := fareTable[left+"|"+right]
	if !ok {
		return 0, platform.Bad("bad area")
	}
	return fare, nil
}

func Surged(open, drivers int) bool {
	return drivers > 0 && open >= drivers
}

func Price(base int, surged bool, off int) int {
	fare := base
	if surged {
		fare = base * 2
	}
	fare -= off
	if fare < 1 {
		fare = 1
	}
	return fare
}
