// Ye Pura Code pointer struct and CRUD operations ke liye hai. Isse aapko samajh aayega ki pointer struct kaise kaam karta hai aur CRUD operations kaise implement kiye jaate hain.

// package main

// import "fmt"

// type User struct {
// 	ID   int
// 	Name string
// 	Age  int
// }

// func updateUser(u *[]User, name string, age int) {
// 	(*u)[1].Name = name
// 	(*u)[1].Age = age
// }

// func updateUserByID(users *[]User, id int, name string, age int) {
// 	for i, user := range *users {
// 		if user.ID == id {
// 			(*users)[i].Name = name
// 			(*users)[i].Age = age
// 			break
// 		}
// 	}
// }

// func updateUserAge(users []User, id int, newAge int) {
// 	if newAge < 0 {
// 		fmt.Println("Invalid Age")
// 		return
// 	}
// 	found := false
// 	for i, user := range users {
// 		if user.ID == id {
// 			users[i].Age = newAge
// 			found = true
// 			break
// 		}
// 	}
// 	if !found {
// 		fmt.Println("User not found")
// 	}
// }

// func addUser(users *[]User, user User) {
// 	*users = append(*users, user)
// }

// func deleteUserByID(users *[]User, id int) {
// 	found := false
// 	for i, user := range *users {
// 		if user.ID == id {
// 			*users = append((*users)[:i], (*users)[i+1:]...)
// 			found = true
// 			fmt.Println("User deleted successfully")
// 			break
// 		}
// 	}
// 	if !found {
// 		fmt.Println("User not found")
// 	}
// }

// func findUserByID(users []User, id int) *User {
// 	for i := range users {
// 		if users[i].ID == id {
// 			return &users[i]
// 		}
// 	}
// 	return nil
// }

// func main() {

// 	users := []User{
// 		{ID: 1, Name: "Irfan Khan", Age: 20},
// 		{ID: 2, Name: "John Doe", Age: 25},
// 		{ID: 3, Name: "Alice Smith", Age: 28},
// 	}

// 	// Loop of all the users
// 	for _, user := range users {
// 		fmt.Println("User ID:", user.ID, "Name:", user.Name, "Age:", user.Age)
// 	}

// 	// Printing the users whose age is greater than 25
// 	for _, user := range users {
// 		if user.Age > 25 {
// 			fmt.Println("Name:", user.Name, "-", "Age:", user.Age)
// 		}
// 	}

// 	// Updating the name and age of the user whose ID is 2
// 	for i, user := range users {
// 		if user.ID == 2 {
// 			users[i].Name = "Babayaga"
// 			users[i].Age = 30
// 		}
// 	}

// 	//Updating the name and age 1. User ka pointer receive karo, Name update karo, Age update karo, Original struct mein changes reflect hone chahiye.
// 	updateUser(&users, "Babayaga", 30)
// 	updateUserByID(&users, 2, "John Wick", 30)
// 	updateUserAge(users, 2, 8)

// 	addUser(&users, User{ID: 4, Name: "Bob Johnson", Age: 35})

// 	deleteUserByID(&users, 3)

// 	fmt.Println("Updated Users:", users)

// 	user := findUserByID(users, 2)

// 	if user != nil {
// 		fmt.Println(user.Name, user.Age)
// 	} else {
// 		fmt.Println("User not found")
// 	}

// }

// Ye Pura code Maps ke liye hai. Isse aapko samajh aayega ki maps kaise kaam karte hain aur unke saath kaise operations perform kiye jaate hain.

package main

import (
	"fmt"
)

func main() {
// 	marks := map[string]int{
//     "Irfan": 85,
//     "John":  75,
//     "Alice": 90,
//     "Bob":   65,
// }

//  irfanMarks := marks["Irfan"]
//  aliceMarks := marks["Alice"]
//  davidMarks := marks["David"] 
//  name, exists := marks["David"]
//  if !exists {
//      fmt.Println("David's marks not found in the map.")
//  } else {
//      fmt.Println("David's Marks:", name)
//  }
//  fmt.Println("Irfan's Marks:", irfanMarks)
//  fmt.Println("Alice's Marks:", aliceMarks)
//  fmt.Println("David's Marks:", davidMarks)

//     employees := map[int]string{
//     101: "Irfan",
//     102: "John",
//     103: "Alice",
// }

//     employees[104] = "Bob"
//     employees[102] = "John Wick"
//     delete(employees, 103)
//     fmt.Println("Updated Employees:", employees)


// employees := map[int]string{
//     101: "Irfan",
//     102: "John",
//     103: "Alice",
//     104: "Bob",
// }

// for id, name := range employees {
//     fmt.Println("Employee ID:", id, "Name:", name)
// }

// fmt.Println("Total Employees:", len(employees))

// sentence := "go is awesome and go is powerful and go is simple"
//  mappedSentence := strings.Fields(sentence)
//   countsWords := make(map[string]int)
//  for _, word := range mappedSentence {
//      countsWords[word]++
//  }
//  fmt.Println(countsWords)

type Employee struct {
    Name   string
    Salary int
}

employees := map[int]Employee{
    101: {Name: "Irfan", Salary: 50000},
    102: {Name: "John", Salary: 60000},
}

for id, emp := range employees{
    fmt.Println("Employee ID:", id, "Name:", emp.Name, "Salary:", emp.Salary)
}

appendUser := Employee{Name: "Alice", Salary: 70000}
employees[103] = appendUser

// Salary update 
// employees[102] = Employee{Name: "John", Salary: 75000}

// Better Approach for updating salary
emp := employees[102]
emp.Salary = 75000
employees[102] = emp

delete(employees, 101)

fmt.Println("Updated Employees:", employees)
}
