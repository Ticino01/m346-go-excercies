package main

import "fmt"

func main() {
	// TODO: declare a type for Student (with first and last name)
	type Student struct {
		FirstName string
		LastName  string
	}
	// TODO: declare a type for Class (consisting of multiple students)
	type Class struct {
		Students []Student
	}
	// TODO: declare a map of modules being attended by multiple classes
	type Module struct {
		Name    string
		Classes []Class
	}
	// TODO: output everything using fmt.Println()
	fmt.Println("Module:", Module{
		Name: "M346 - Go Programming",
		Classes: []Class{
			{
				Students: []Student{
					{FirstName: "Max", LastName: "Mustermann"},
					{FirstName: "Bob", LastName: "Johnson"},
				},
			},
		},
	})
}
