package main

import "fmt"

func main() {

	jenil := User{"Jenil", "jenil@go.dev", true, 20}

	fmt.Println(jenil)
	// {Jenil jenil@go.dev true 20}
	jenil.GetStatus()
	// true
	jenil.changeEmail()
	// test@go.dev
	fmt.Println(jenil)
	// {Jenil jenil@go.dev true 20}

	// note that above we have changed the email , however it is not updated , as we have passed the copy of struct

}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

// adding a method to struct User

func (u User) GetStatus() {
	fmt.Println(u.Status)
}

func (u User) changeEmail() {
	u.Email = "test@go.dev"
	fmt.Println(u.Email)
}
