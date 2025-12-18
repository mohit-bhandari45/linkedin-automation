package stealth

import (
	"math/rand"
	"time"
)

func HumanPause(minMs, maxMs int) {
	d := rand.Intn(maxMs - minMs) + minMs;
	time.Sleep(time.Duration(d) * time.Millisecond);
}