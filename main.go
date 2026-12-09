package main

import (
	"fmt"
	"log"

	"github.com/ecenn/koda-b10-goweekly/internal/geometry"
	"github.com/ecenn/koda-b10-goweekly/internal/management"
	"github.com/ecenn/koda-b10-goweekly/internal/processnum"
	"github.com/ecenn/koda-b10-goweekly/internal/webfetcher"
)

func main() {
	// package processnum
	fmt.Print("\n---------- TASK 1 ----------\n")
	// var numbers []int // input nil
	// var numbers = []int{}        // input kosong
	var numbers = []int{1, 2, 3} // input valid
	processnum.ProcessNum(numbers, processnum.CBPlusTwo)

	// package webfetcher
	fmt.Print("\n---------- TASK 2 ----------\n")
	ReceiverFetch()

	// package management
	fmt.Print("\n---------- TASK 3 ----------\n")
	var database = management.InventoryManager{ItemId: management.Data}
	fmt.Println("~~~", "Sistem inisialisasi:", database.ItemId, "~~~")

	var mouse = management.Item{Id: 1, Name: "Mouse Logitech", Stock: 2}
	var keyboard = management.Item{Id: 2, Name: "Keyboard Rexus", Stock: 2}
	var monitor = management.Item{Id: 3, Name: "Monitor TCL", Stock: 2}
	database.AddItem("MS-1", &mouse)
	database.AddItem("KB-2", &keyboard)
	database.AddItem("MN-3", &monitor)
	fmt.Println("~~~", "Tambah 3 barang:", database.ItemId, "~~~")

	database.AddItem("MN-3", &monitor) // error: item already registered

	database.GetItem("MS-1") // valid
	database.GetItem("MS-2") // error: item not found

	// package geometry
	fmt.Print("\n---------- TASK 4 ----------\n")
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
