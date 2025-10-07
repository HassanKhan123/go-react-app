package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
	var myName string = "Alice"
	const mySecondName string = "Smith"

	myThirdName := "Johnson"
	fmt.Println("My name is", myName, mySecondName, myThirdName)
}
