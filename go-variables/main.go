package main

import "fmt"

func main(){
	//Explicit type declaration
	var name string = "John Doe"
	var age int = 30
	var height float64 = 5.8
	var isStudent bool = false
	fmt.Println("~~ Explicit type Declartion in Go ~~")
	fmt.Printf("Name: %s\nAge: %d\nHeight: %.2f\nStudent: %t\n", name, age, height, isStudent)
	TypeInference()
	ShortDeclaration()
	ZeroValues()
	ConstantDeclarations()
	HandsOnFunc()
	ReverseFunction()
}

func TypeInference(){
	var name = "John"
	var age = 30
	var height = 5.8
	var isStudent = false
	fmt.Println("~~ Type Interface in Go ~~")
	fmt.Printf("%s is of %T\n%d is of %T\n%.1f is of %T\n%t is of %T\n",name,name,age,age,height,height,isStudent,isStudent)
}

func ShortDeclaration(){
	//short form - used only inside function...
	name := "John Doe"
	age := 30
	height := 5.8
	isStudent := false

	//multiple variable at once
	x, y := 10, 20
	firstName, lastName := "John", "Doe"
	fmt.Println("~~ Short Declaration in Go ~~")
	fmt.Println("Name:",name,"Age:",age,"Height:",height,"Student:", isStudent)
	fmt.Println("~~ Multiple Variables Declaration in Go ~~")
	fmt.Println(x, y, firstName, lastName)
}

func ZeroValues(){
	var name string // "empty string"
	var age int //0
	var height float64 //0.0
	var isStudent bool // false
	var price float32 //0.0
	var letter byte //0
	fmt.Println("~~ Defaults Value in Go ~~")
	fmt.Printf("%s -- %d -- %.1f -- %t -- %.2f -- %v\n", name,age,height,isStudent,price,letter)
}

func ConstantDeclarations(){
	const pi = 3.14159
	const greetings = "Hello"

	//Multiple Constants
	const (
		statusOK = 200
		statusNotFound = 404
		appName = "Learning Go"
	)
	fmt.Println("~~ Constants in Go ~~")
	fmt.Println(pi, greetings, statusOK)

}

func HandsOnFunc(){
	var name string = "John Doe"
	age := 0
	var height float64
	likesGo := true
	const currentYear = 2026

	fmt.Printf("Name %s\n", name)
	fmt.Printf("Age %d\n",age)
	fmt.Printf("Height: %.2f\n",height)
	fmt.Printf("Likes Go: %t\n", likesGo)
	fmt.Printf("Year: %d\n",currentYear)
}

func ReverseFunction(){
	a,b := 5, 10
	fmt.Printf("Before: a=%d, b=%d\n", a, b)
	// a = a+b
	// b = a-b
	// a = a-b
	a, b = b, a
	fmt.Printf("After: a=%d, b=%d\n", a, b)

}