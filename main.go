package main

import (
	"log"

	"github.com/ecenn/koda-b10-goweekly/internal/geometry"
	"github.com/ecenn/koda-b10-goweekly/internal/processnum"
	"github.com/ecenn/koda-b10-goweekly/internal/webfetcher"
)

func main() {
	// CASE 1 - package processnum
	// var numbers []int            // input nil
	// var numbers = []int{}        // input kosong
	var numbers = []int{1, 2, 3} // input valid
	processnum.ProcessNum(numbers, processnum.CBPlusTwo)

	// CASE 2 - package webfetcher
	ReceiverFetch()

	// CASE 3 -

	// CASE 4 - package geometry
	d := geometry.Data{
		Cube: geometry.Cube{Side: 4.0},
		Tube: geometry.Tube{Radius: 10.0, Height: 5.0},
	}
	geometry.Calculate(d)
}

var urldummy = []string{
	"https://www.google.com/",
	"https://www.youtube.com/",
	"https://www.facebook.com/",
	"https://www.instagram.com/",
	"https://web.whatsapp.com/",
}

func ReceiverFetch() {
	c := make(chan string)

	go func() {
		SenderFetch(c)
	}()

	for range len(urldummy) {
		url := <-c
		webfetcher.WebFetcher(url)
		log.Printf("")
	}
}

func SenderFetch(c chan<- string) {
	defer close(c)

	for _, url := range urldummy {
		c <- url
	}
}
