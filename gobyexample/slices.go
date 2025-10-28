package main

import (
	"fmt"
	"slices"
	"strconv"
)

func main(){
	s := make([]string , 3)
	for i:=range 3 {
		fmt.Println(i)
		s[i] = strconv.Itoa(i)
	}
	s = append(s,"43")
	fmt.Println(s)
	c:= make([]string,10)
	copy(c[:2],s)
	fmt.Println(c)
	t:= []string {"shreyank","Sh","abc"}
	fmt.Println(t)
	if slices.Equal(c[:2],s[:2]){
		fmt.Println("yes they  are")
	}

	m:= make(map[string]int)
	m["Shrey"]  = 3
	m["Shr"] = 4
	fmt.Println(m)
	delete(m,"Shrey")
	
	if len(m)!=0{
		for i,k := range m{
		fmt.Println(i,k)
	}}else{
		fmt.Println("ITs empty lil bro")
	}
	clear(m)
	fmt.Println(vals(3,5))


	// First way of calling vardiac 
	fmt.Println(sum(1,2,3,4,5,6,7,7,6,54,3,2,1,))

	//with slice 
	slice:=[]int{1,2,3,4,4,5,5,4,3,3,54,5,3,3,2,2,34,3,2,3,5,4,3}
	fmt.Println(sum(slice...))
	x:=1
	y:=2
	z:=3
	sums(&x,&y,&z)
	fmt.Println(x,y,z)


}


func vals(a int , b int) (int , int ){
	return b,a
}


// Variadic functions 

func sum(num ...int) int {
	s:=0
	for k := range num{
		s+=k
	}
	return s
}

func sums(num ...*int){
	for _,i:=range num{
		*i*=2
	}
}