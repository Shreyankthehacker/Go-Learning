package main

import (
	"fmt"
	"time"
)

func say(x string){
	for i:=0;i<5;i++{
		time.Sleep(100*time.Millisecond)
		fmt.Printf("%q",x)
	}
}

func sum(s []int , c chan int , flag bool)  {
	sum :=0
	for _,v := range s{
		sum+=v
		if flag {
			fmt.Println("first half")
		}else{
			fmt.Println("second half")
		}
	}
	c <- sum
}

func main(){
	go say("hello")
	say("Shreyank")


	s := []int{2,3,4,5,6,7,8,6}
	c:= make(chan int)
	go sum(s[len(s)/2:],c,true)
	go sum(s[:len(s)/2],c,false)
	x,y:= <-c , <-c
	fmt.Println(x,y,x+y)
}