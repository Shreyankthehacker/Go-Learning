package main

	
import (
    "fmt"
)

func whoami(i interface{}){
	switch t:=i.(type){
	case bool:
		fmt.Println("this is bool",t)
		fmt.Println("This is continuation")
	case int:
		fmt.Println("this is int")
	default:
		fmt.Println("IDK broo")
	}
}

func main(){
	whoami(true)
	whoami("Shreyank")
	whoami(4)
}


