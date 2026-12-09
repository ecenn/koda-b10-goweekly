package management

import (
	"errors"
	"fmt"
)

type Item struct {
	Id    int
	Name  string
	Stock int
}

type InventoryManager struct {
	ItemId map[string]*Item
}

var Data = make(map[string]*Item)

func (inv InventoryManager) AddItem(id string, item *Item) {
	// error handling
	if Data[id] != nil {
		err := errors.New("Item is already registered")
		fmt.Println("Error:", err)
		return
	}

	Data[id] = item
	fmt.Println(item.Name, "is successfully added")
}

func (inv InventoryManager) GetItem(id string) {
	// error handling
	if Data[id] == nil {
		err := errors.New("Item is not found")
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Item Received:", Data[id].Name)
}
