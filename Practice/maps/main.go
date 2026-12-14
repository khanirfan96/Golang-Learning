//Ye Pura code Maps ke liye hai. Isse aapko samajh aayega ki maps kaise kaam karte hain aur unke saath kaise operations perform kiye jaate hain.

package main

import "fmt"

// "strings"

type Student struct {
	Name  string
	Marks int
}

// func addStudents(students map[int]Student, id int, student Student) {
// 	for ID := range students {
// 		if ID == id {
// 			fmt.Println("Student Already Exist")
// 			return
// 		}
// 	}
// 	students[id] = student
// }

// func getStudentByID(students map[int]Student, id int) *Student {
// 	student, exist := students[id]

// 	if !exist {
// 		return nil
// 	}

// 	return &student
// }

// func updateStudentMarks(students map[int]Student, id int, marks int) {

// 	if marks < 0 {
// 		fmt.Println("Marks canot be less than 0")
// 		return
// 	}

// 	for ID := range students {
// 		if ID == id {
// 			student := students[id]
// 			student.Marks = marks
// 			students[id] = student
// 			fmt.Println("Updated Student", student)
// 			break
// 		} else {
// 			fmt.Println("Student not found")
// 		}
// 	}

// }

func deleteStudentByID(students map[int]Student, id int) {
	student, exist := students[id]

	if !exist {
		fmt.Println("Student Not Found")
	} else {
		delete(students, id)
		fmt.Println("Student Deleted Successfully", student)
	}
}

func main() {
	// marks := map[string]int{
	// 	"Irfan": 85,
	// 	"John":  75,
	// 	"Alice": 90,
	// 	"Bob":   65,
	// }

	// irfanMarks := marks["Irfan"]
	// aliceMarks := marks["Alice"]
	// davidMarks := marks["David"]
	// name, exists := marks["David"]
	// if !exists {
	// 	fmt.Println("David's marks not found in the map.")
	// } else {
	// 	fmt.Println("David's Marks:", name)
	// }
	// fmt.Println("Irfan's Marks:", irfanMarks)
	// fmt.Println("Alice's Marks:", aliceMarks)
	// fmt.Println("David's Marks:", davidMarks)

	// employees := map[int]string{
	// 	101: "Irfan",
	// 	102: "John",
	// 	103: "Alice",
	// }

	// employees[104] = "Bob"
	// employees[102] = "John Wick"
	// delete(employees, 103)
	// fmt.Println("Updated Employees:", employees)

	// employees := map[int]string{
	// 	101: "Irfan",
	// 	102: "John",
	// 	103: "Alice",
	// 	104: "Bob",
	// }

	// for id, name := range employees {
	// 	fmt.Println("Employee ID:", id, "Name:", name)
	// }

	// fmt.Println("Total Employees:", len(employees))

	// sentence := "go is awesome and go is powerful and go is simple"
	// mappedSentence := strings.Fields(sentence)
	// countsWords := make(map[string]int)
	// for _, word := range mappedSentence {
	// 	countsWords[word]++
	// }
	// fmt.Println(countsWords)

	// type Employee struct {
	// 	Name   string
	// 	Salary int
	// }

	// employees := map[int]Employee{
	// 	101: {Name: "Irfan", Salary: 50000},
	// 	102: {Name: "John", Salary: 60000},
	// }

	// for id, emp := range employees {
	// 	fmt.Println("Employee ID:", id, "Name:", emp.Name, "Salary:", emp.Salary)
	// }

	// appendUser := Employee{Name: "Alice", Salary: 70000}
	// employees[103] = appendUser

	// Salary update
	// employees[102] = Employee{Name: "John", Salary: 75000}

	// Better Approach for updating salary
	// emp := employees[102]
	// emp.Salary = 75000
	// employees[102] = emp

	// delete(employees, 101)

	// fmt.Println("Updated Employees:", employees)

	//********** Map me advance Student Management System implement kr rhe ***********//

	students := map[int]Student{
		101: {Name: "Irfan", Marks: 85},
		102: {Name: "John", Marks: 75},
		103: {Name: "Alice", Marks: 55},
		104: {Name: "Bob", Marks: 25},
	}

	// addStudents(students, 105, Student{Name: "Bobby", Marks: 05})
	// fmt.Println("Student Added", students)

	// student := getStudentByID(students, 101)

	// if student != nil {
	// 	fmt.Println("Name:", student.Name)
	// 	fmt.Println("Marks:", student.Marks)
	// } else {
	// 	fmt.Println("Student not found")
	// }

	// updateStudentMarks(students, 101, 100)

	deleteStudentByID(students, 104)
	fmt.Println("Students List...", students)
}
