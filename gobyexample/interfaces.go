package main

import (
	"fmt"
	"math"
)


type shape interface{
	area() float64
	per() float64
}

type rect struct{
	width,height float64
}

type circle struct{
	radius float64
}

func (r rect) area() float64{
return r.height*r.width
}

func(r rect) per() float64{
	return 2*r.height*r.width
}

func (c circle)area() float64{
	return math.Pi*c.radius*c.radius
}



func measure(s shape){
fmt.Println(s , s.area() , s.per())
}

func isRect(s shape){
	r,ok:=s.(rect)
	if ok{
		fmt.Println("Yes this is rectangle with height an width",r.height,r.width)
	}else{
		fmt.Println("Cmon mannnn this aint rectangle")
	}

}

func main(){
	r := rect{43,23}
	c :=circle{3}
	measure(r)
	// measure(c)
	fmt.Println(c.area())
}


