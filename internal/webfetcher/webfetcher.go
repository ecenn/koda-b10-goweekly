package webfetcher

import (
	"fmt"
	"math/rand/v2"
	"time"
)

func WebFetcher(url string) {
	r := rand.IntN(1000)
	time.Sleep(time.Millisecond * time.Duration(r))
	fmt.Printf("Fetched: %s\n", url)
}
