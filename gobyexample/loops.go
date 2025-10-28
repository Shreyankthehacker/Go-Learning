package main

import (
	"fmt"
)


func main(){
	i:=1
	for ;i<=10;i++{
		fmt.Println(i)
	}
	for i:=range 3{  // this i is local variable within for loop
		fmt.Println(i)
	}
	fmt.Println(i)

	for i<15{
		fmt.Println(i) // i++ inside doesnt work
		if i<12 {
			i++
		}else {
			i++
			print(".")
		}
	}


	if num:=9; num>10{
		fmt.Println("greater than 10")
	}else{
		fmt.Println(num)  // can use the var num here 
	}
}

// there is no ternary operator in go ......