package main

import "fmt"

func main() {
	fmt.Println(startupMessage("Syncroom"))

}

func startupMessage(name string) string {
	return name + " scaffold ready"
}
