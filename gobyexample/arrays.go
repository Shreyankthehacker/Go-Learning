package main

import "fmt"

func main(){
	var a [5]int

	b:= [5]int{1,2,3,4,5}
	c:= [...]int{2,3,4,56,6} // when size isnt known 
	d:= [...]int{180,3:400,500}


	var matrix [2][3] int 
	matrix = [2][3]int {
		{1,2,3},
		{3,4,56},

	}
	fmt.Println(matrix,a,b,c,d)
}