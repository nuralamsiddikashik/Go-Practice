package basics

import "fmt"

func VariablesDemo() {
	var name string = "Ashik"
	age := 28
	isDeveloper := true

	fmt.Println("Name", name)
	fmt.Println("Age", age)
	fmt.Println("Developer", isDeveloper)

	var a string = "ashik"
	var b int = 12
	var c bool

	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(c)

	var (
		aa int
		bb int     = 1
		cc float32 = 3.40
		dd string  = "hello"
	)

	fmt.Println(aa)
	fmt.Println(bb)
	fmt.Println(cc)
	fmt.Println(dd)

}
