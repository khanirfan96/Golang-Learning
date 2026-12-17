package main

import (
	// "bufio"
	"fmt"
	// "os"
	// "strconv"
	// "strings"
)

type Product struct {
	Name     string
	Price    float64
	Quantity int
}

type Service struct {
	Name        string
	Hours       int
	RatePerHour float64
}

type Billable interface {
	Total() float64
}

func (p Product) Total() float64 {
	return p.Price * float64(p.Quantity)
}

func (s Service) Total() float64 {
	return float64(s.Hours) * s.RatePerHour
}

func PrintBill(b Billable) {
	fmt.Printf("Bill: %.2f\n", b.Total())
}

// func (p Product) IsValid() bool {
// 	return p.Name != "" && p.Price > 0 && p.Quantity > 0
// }

// func (p Product) IsValid() bool {
// 	if p.Name != "" && p.Price > 0 && p.Quantity > 0 {
// 		return true
// 	}
// 	return false
// }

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

	// var name string
	// var age int
	// var marks float64

	// fmt.Println("Enter student details:")

	// count, err := fmt.Scanln(&name, &age, &marks)

	// fmt.Println("Count:", count)
	// fmt.Println("Error:", err)

	// fmt.Println("Name:", name)
	// fmt.Println("Age:", age)
	// fmt.Println("Marks:", marks)

	// fmt.Printf("---- Student Details -----\n")
	// fmt.Printf("Name: %s, \n Age: %d, \n Marks: %.2f \n", name, age, marks)

	// fmt.Printf("----- Data Types ----- \n")
	// fmt.Printf("Name: %T, \n Age: %T, \n Marks: %T", name, age, marks)

	// var name string
	// var id int
	// var department string
	// var salary float64

	// fmt.Println("Enter employee details:")

	// count, err := fmt.Scanln(&name, &id, &department, &salary)

	// fmt.Println("Count:", count)
	// fmt.Println("Error:", err)

	// fmt.Printf("---- Employee Details -----\n")
	// fmt.Printf("Employee Name : %s\n", name)
	// fmt.Printf("Employee ID   : %d\n", id)
	// fmt.Printf("Department    : %s\n", department)
	// fmt.Printf("Salary        : %.2f\n", salary)

	// fmt.Printf("----- Data Types ----- \n")
	// fmt.Printf("Name: %T, \n Employee ID:: %T, \n Department: %T, \n Salary: %T", name, id, department, salary)

	// reader := bufio.NewReader(os.Stdin)

	// fmt.Print("Enter your full name: ")
	// name, _ := reader.ReadString('\n')
	// fmt.Printf("Before trim: %q, length: %d\n", name, len(name))

	// name = strings.TrimSpace(name)
	// fmt.Printf("After trim:  %q, length: %d\n", name, len(name))

	// fmt.Print("Enter your city name: ")
	// city, _ := reader.ReadString('\n')
	// fmt.Printf("Before trim: %q, length: %d\n", city, len(city))

	// city = strings.TrimSpace(city)
	// fmt.Printf("After trim:  %q, length: %d\n", city, len(city))

	// fmt.Printf("Namaste %s from %s!\n", name, city)

	// reader := bufio.NewReader(os.Stdin)

	// fmt.Print("Enter The first number  \n")
	// input1, _ := reader.ReadString('\n')
	// input1 = strings.TrimSpace(input1)

	// fmt.Print("Enter The second number \n")
	// input2, _ := reader.ReadString('\n')
	// input2 = strings.TrimSpace(input2)

	// num1, err1 := strconv.Atoi(input1)
	// num2, err2 := strconv.Atoi(input2)

	// fmt.Println("Error for first input: ", err1)
	// fmt.Println("Error for second input: ", err2)

	// sum := num1 + num2
	// product := num1 * num2

	// fmt.Printf("Sum of the two digits: %d\n", sum)
	// fmt.Printf("Product of the two digits: %d\n", product)

	// reader := bufio.NewReader(os.Stdin)

	// fmt.Println("Enter the product name: ")
	// input1, _ := reader.ReadString('\n')
	// product := strings.TrimSpace(input1)

	// if product == "" {
	// 	fmt.Println("Please enter product name")
	// 	return
	// }

	// fmt.Println("Enter the price of the product: ")
	// input2, _ := reader.ReadString('\n')
	// input2 = strings.TrimSpace(input2)
	// price, err := strconv.ParseFloat(input2, 64)

	// if err != nil{
	// 	fmt.Println("Please enter a price")
	// 	return
	// }

	// if price <= 0 {
	// 	fmt.Println("Price can't be less than 0")
	// 	return
	// }

	// fmt.Println("Enter the quantity of the product: ")
	// input3,_ := reader.ReadString('\n')
	// input3 = strings.TrimSpace(input3)
	// quantity, err := strconv.Atoi(input3)

	// if err != nil{
	// 	fmt.Println("Quantity must be a whole number")
	// 	return
	// }

	// if quantity <= 0 {
	// 	fmt.Println("Quantity can't be less than 0")
	// 	return
	// }

	// total := price * float64(quantity)

	// fmt.Println("----- BILL -----")
	// fmt.Println("Product  :", product)
	// fmt.Printf("Price    : %.2f\n", price)
	// fmt.Println("Quantity :", quantity)
	// fmt.Printf("Total    : %.2f\n", total)

	// reader := bufio.NewReader(os.Stdin)

	// fmt.Print("Enter file name: ")
	// input, _ := reader.ReadString('\n')
	// input = strings.TrimSpace(input)

	// if input == "" {
	// 	fmt.Println("❌ Please enter a file name.")
	// 	return
	// }

	// file, err := os.Open(input)
	// if err != nil {
	// 	fmt.Println("❌ File not found:", input)
	// 	fmt.Println("Debug:", err)
	// 	fmt.Printf("Debug type: %T\n", err)
	// 	return
	// }

	// fmt.Println("✅ File opened:", input)
	// file.Close()

	// p1 := Product{Name: "Dairy Milk", Price: 50.20, Quantity: 10}
	// p2 := Product{Name: "Roland", Price: 10.00, Quantity: 0}

	// if p1.IsValid() {
	// 	total := p1.Total()
	// 	fmt.Printf("Total: %.2f\n", total)
	// } else {
	// 	fmt.Println("Invalid Product:", p1.Name)
	// }

	// if p2.IsValid() {
	// 	total := p2.Total()
	// 	fmt.Printf("Total: %.2f\n", total)
	// } else {
	// 	fmt.Println("Invalid Product:", p2.Name)
	// }

	// Expected Output
	// p1 = It will print Total
	// p2 = Invalid Product: Roland

	p := Product{"Notebook", 40, 3}
	s := Service{"Repair", 2, 150.50}

	PrintBill(p)
	PrintBill(s)
	
	// Expected 
	// Bill: 120.00
	// Bill: 301.00

}
