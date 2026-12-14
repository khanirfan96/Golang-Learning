package main

import "fmt"

func main() {

	// var age int
	// fmt.Println("Enteer your age :- ")
	// fmt.Scan(&age)
	// newAge := age + 5
	// fmt.Println("Your current age is:", age)
	// fmt.Println("Your age after 5 years will be: ", newAge)

	// var age int
	// var name string
	// var marks float64

	// fmt.Println("Students details......")
	// fmt.Scanln(&age, &name, &marks)

	// fmt.Println("Students details......")
	// fmt.Println("Name :", name)
	// fmt.Println("Age :", age)
	// fmt.Println("Marks :", marks)

	var name string
	var age int
	var marks float64

	fmt.Println("Enter student details:")

	count, err := fmt.Scanln(&name, &age, &marks)

	fmt.Println("Count:", count)
	fmt.Println("Error:", err)

	// fmt.Println("Name:", name)
	// fmt.Println("Age:", age)
	// fmt.Println("Marks:", marks)

	fmt.Printf("---- Student Details -----\n")
	fmt.Printf("Name: %s, \n Age: %d, \n Marks: %.2f \n", name, age, marks)

	fmt.Printf("----- Data Types ----- \n")
	fmt.Printf("Name: %T, \n Age: %T, \n Marks: %T", name, age, marks)
}
