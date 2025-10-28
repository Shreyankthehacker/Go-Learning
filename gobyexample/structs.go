package main

import "fmt"


type person struct{
	name string 
	age int 
}

func newPerson(name string )*person{
	return &person{name:name}
}

func ( p *person) doubleAge() *person{
	p.age*=2
	return p
}
func ( p *person) tripleAge() *person{
	p.age*=3
	return p
}

func main(){
 fmt.Println(person{"bob",23})
 s:= newPerson("Shreyank")
 fmt.Println(s.age)
 fmt.Printf("%T\n",*s)



 dog:=struct{
	name string 
	age int
 }{
	"Tuffy",23,
 }
 fmt.Println(dog)

s.age=1
 s.doubleAge().tripleAge()
 fmt.Print(s)

}
