//Ye Pura Code pointer struct and CRUD operations ke liye hai. Isse aapko samajh aayega ki pointer struct kaise kaam karta hai aur CRUD operations kaise implement kiye jaate hain.

package main

import "fmt"

// type User struct {
// 	ID   int
// 	Name string
// 	Age  int
// }

type Employee struct {
	ID         int
	Name       string
	Department string
	Salary     float64
}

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

//******** Mini Employee Management System using pointer struct and slice operations ********//

// func addEmployee(employees *[]Employee, employee Employee) {
// 	*employees = append(*employees, employee)
// }

// func getemloyeeByID(employees []Employee, id int) *Employee {
// 	for i := range employees {
// 		if employees[i].ID == id {
// 			return &employees[i]
// 		}
// 	}
// 	fmt.Println("Employee not found")
// 	return nil
// }

// func updateEmployeeSalary(employees []Employee, id int, newSalary float64) *Employee {
// 	for i := range employees {
// 		if employees[i].ID == id {
// 			employees[i].Salary = newSalary
// 			return &employees[i]
// 		}
// 	}
// 	fmt.Println("Employee not found")
// 	return nil
// }

// func deleteEmployeeByID(employees *[]Employee, id int) bool {
// 	for i, employee := range *employees {
// 		if employee.ID == id {
// 			*employees = append((*employees)[:i], (*employees)[i+1:]...)
// 			return true
// 		}
// 	}
// 	fmt.Println("Not Deleted")
// 	return false
// }

func getAllEmployees(employees []Employee) {
	if len(employees) == 0 {
		fmt.Println("No data found")
		return
	}
	for _, emp := range employees {
		fmt.Println("Employee ID -", emp.ID, ",", "Name - ", emp.Name, ",", "Department - ", emp.Department, ",", "Salary - ", emp.Salary)
	}
}

func main() {

	//******** Mini Employee Management System using pointer struct and slice operations ********//

	employees := []Employee{
		{ID: 1, Name: "Irfan", Department: "IT", Salary: 50000},
		{ID: 2, Name: "John", Department: "HR", Salary: 45000},
		{ID: 3, Name: "Alice", Department: "Finance", Salary: 60000},
	}

	// addEmployee(&employees, Employee{ID: 4, Name: "Bob", Department: "Marketing", Salary: 70000})
	// fmt.Println("Added Employees...", employees)

	// emp := getemloyeeByID(employees, 3)
	// if emp != nil {
	// 	fmt.Println("Employee:", *emp)
	// } else {
	// 	fmt.Println("Employee not found")
	// }

	// empSalary := updateEmployeeSalary(employees, 3, 90000)

	// if empSalary != nil {
	// 	fmt.Println("Updated Employee Salary:", *empSalary)
	// } else {
	// 	fmt.Println("Employee not found")
	// }

	// deletedEmployee := deleteEmployeeByID(&employees, 3)

	// fmt.Println("Employee deleted:", deletedEmployee)
	// fmt.Println("Remaining employees:", employees)

	getAllEmployees(employees)

	//******** End Mini Employee Management System using pointer struct and slice operations ********//

	// users := []User{
	// 	{ID: 1, Name: "Irfan Khan", Age: 20},
	// 	{ID: 2, Name: "John Doe", Age: 25},
	// 	{ID: 3, Name: "Alice Smith", Age: 28},
	// }

	// Loop of all the users
	// for _, user := range users {
	// 	fmt.Println("User ID:", user.ID, "Name:", user.Name, "Age:", user.Age)
	// }

	// Printing the users whose age is greater than 25
	// for _, user := range users {
	// 	if user.Age > 25 {
	// 		fmt.Println("Name:", user.Name, "-", "Age:", user.Age)
	// 	}
	// }

	// Updating the name and age of the user whose ID is 2
	// for i, user := range users {
	// 	if user.ID == 2 {
	// 		users[i].Name = "Babayaga"
	// 		users[i].Age = 30
	// 	}
	// }

	//Updating the name and age 1. User ka pointer receive karo, Name update karo, Age update karo, Original struct mein changes reflect hone chahiye.
	// updateUser(&users, "Babayaga", 30)
	// updateUserByID(&users, 2, "John Wick", 30)
	// updateUserAge(users, 2, 8)

	//addUser(&users, User{ID: 4, Name: "Bob Johnson", Age: 35})

	// deleteUserByID(&users, 3)

	// fmt.Println("Updated Users:", users)

	// user := findUserByID(users, 2)

	// if user != nil {
	// 	fmt.Println(user.Name, user.Age)
	// } else {
	// 	fmt.Println("User not found")
	// }

}
