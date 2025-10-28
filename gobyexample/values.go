package main

import (
	"fmt"
	"math"
)

func print[T any](x T ){
	fmt.Printf("The value is %v with the datatype %T \n",x,x)
}


func main(){
	 x:=4
	print(x)
	print(true&&false)

	var a = "initial"
	var b,c = 1,"shreyank"
	var e int 
	d:= complex(2,3)
	fmt.Println(a,b,c,e,d)
	print(math.Pi)

	const abc = 3
	print(abc)
	
	
	
}