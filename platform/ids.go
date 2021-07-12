package platform

import "crypto/rand"

const idAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

func NewID() string {
	limit := byte(256 - 256%len(idAlphabet))
	out := make([]byte, 0, 8)
	buf := make([]byte, 16)
	for len(out) < 8 {
		if _, err := rand.Read(buf); err != nil {
			panic(err)
		}
		for _, b := range buf {
			if b >= limit {
				continue
			}
			out = append(out, idAlphabet[int(b)%len(idAlphabet)])
			if len(out) == 8 {
				break
			}
		}
	}
	return string(out)
}
