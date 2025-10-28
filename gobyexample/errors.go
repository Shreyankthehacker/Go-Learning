package main

import (
	"fmt"
	"errors"
)


func f( arg string ) (int , error){
	if arg=="shreyank"{
		return -1,errors.New("Cmon dawg cant use Shreyank")
	}
	return len(arg),nil
}

var ErrPower = errors.New("can't boil water")
func printError()error{
	return fmt.Errorf("making tea: %w", ErrPower)
    
}

func main(){

	_,b:= f("shreyank")
	fmt.Println(b)
	printError()
	
}
