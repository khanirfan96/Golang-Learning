package main

import "fmt"

type User struct {
	Name string
	Age  int
}

// func updateAge(u *User) {
// 	u.Age = 100
// }

// func increment(n *int) {
// 	*n = *n + 1
// }

//func updateStruct(u *User, name string, age int) {
//	if age < 0 {
//		fmt.Println("Invalid Age")
//		return
//	}
//	u.Name = name
//	u.Age = age
//}

// func swap(a, b *int) {
// 	temp := *a
// 	*a = *b
// 	*b = temp
// }

//func swap(a, b *int) {
//	*a, *b = *b, *a
//}

// func rotate(x, y, z *int) {
// 	*x, *y, *z = *z, *x, *y
// }

// func reverse(a, b, c, d *int) {
// 	*a, *b, *c, *d = *d, *c, *b, *a
// }

func updateValues(x *int, y *int) int {
	*x, *y = *y, *x
	add := *x + *y
	return add
}

func main() {

	// x := 10
	// ptr := &x
	// fmt.Println("Value of x----", x)
	// fmt.Println("Address of x----", &x)
	// fmt.Println("Value stored in Pointer----", ptr)
	// fmt.Println("Value at ptr----", *ptr)

	// Pointer to struct

	// user := User{
	// 	Name: "Irfan Khan",
	// 	Age:  30,
	// }
	// updateAge(&user)
	// fmt.Println("Pointer with struct", user)

	// Pointer as Function Parameter

	// x := 10
	// increment(&x)

	// fmt.Println("Pointer Function", x)

	//	user := User{
	//		Name: "Irfan Khan",
	//		Age:  30,
	//	}

	//	updateStruct(&user, "Babayaga", -1)
	//	fmt.Println("updated", user)
	//a := 10
	//b := 20

	//swap(&a, &b)
	//fmt.Println("Swaped", a, b)

	//x := 5
	//y := 10
	//z := 15

	//rotate(&x, &y, &z)
	//fmt.Println("Rotated", x, y, z)

	// a := 10
	// b := 20
	// c := 30
	// d := 40

	// reverse(&a, &b, &c, &d)
	// fmt.Println("Reversed", a, b, c, d)

	// Multiple Pointer Parameters

	a := 5
	b := 10

	sum := updateValues(&a, &b)
	fmt.Println("Updated Values:", a, b)
	fmt.Println("Sum:", sum)

}
