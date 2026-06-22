package main

import (
	"chlo2d/kivi/storage"
	"fmt"
)

func main() {
	fmt.Println("hellur\nyuurrrr")
	storage := storage.NewMemoryStorage()

	storage.Set("a", "apple")
	storage.Set("b", "banana")
	storage.Set("c", "canteloupe")

	a, _ := storage.Get("a")
	b, _ := storage.Get("b")
	c, _ := storage.Get("c")

	storage.Delete("a")
	storage.Set("c", "cherry")
	c, _ = storage.Get("c")
	a, _ = storage.Get("a")

	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(c)
}
