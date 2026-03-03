package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	var user1 User

	user1 = User{
		Name: "Rakib",
		Age:  26,
	}

	fmt.Println("Name: ", user1.Name)
	fmt.Println("Age: ", user1.Age)

	user2 := User{
		Name: "Sadman",
		Age:  27,
	}

	fmt.Println("Name: ", user2.Name)
	fmt.Println("Age: ", user2.Age)
}
