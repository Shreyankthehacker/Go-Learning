package main // this file belongs to 'main' package 

import (
	"fmt" // all related to the print 
	"math/rand"
	"math"
	"runtime"
)

func add(x int , y int ) int {
	return x+y
}

func swap(x string , y string)(string , string){
	return y,x
}
func print(a string , b string){
	fmt.Println("Value of a is ",a," value of b is ",b)
}

func mul(x int , y int ) ( a int , b int){
	b = x*y;
	return a,b;
}

var flag bool


func printType[T any](x T) {
	fmt.Printf("The value of the variable is %v and the dtype is %T\n", x, x)
}

func main(){
	defer fmt.Println("THis is pushed into stack")
	fmt.Println("Hello mann",rand.Intn(10));  // utf-8 encoding
	fmt.Println(math.Pi)
	fmt.Println(add(32,34))
	a := "Max"
	b := "Verstappen"
	print(a,b);
	c,d:=swap(a,b);
	print(a,b)
	print(c,d)
	e,f:= mul(32,23)
	fmt.Println(e,f) // by default we get 0 if while returning we leave variable 
	i:= 7;
	var j int;
	fmt.Println(i,j);
	printType(i)

	for  i=0;i<10;i++ {
		fmt.Println(i)
	}

	os:= runtime.GOOS
	switch os{
	case "linux":
		fmt.Println("OS is linux with ",runtime.GOARCH)
	
	default :
	fmt.Println("Cmon man")
	}




	p:= &i;
	fmt.Println(*p);
	printType(i)
	*p = 45;
	printType(i)
	printType(p)

	var coord Coordinate;
	cor := Coordinate{1,2};
	printType(cor)
	printType(coord)
	primes:= [6] int{2,3,4,5,6,7}
	slice:= []int{23,4,5,6,6,7}
	printType(primes)
	

	slice = append(slice,90,56,54,32)
	//slice = append(slice,slice)
	printType(slice)
	mp := make(map[string]Coordinate)
	m:= map[string]Coordinate{}
	mp["Shreyank"] = Coordinate{2,3};
	m["Sh"] = Coordinate{3,4}
	printType(mp)
	printType(m)
	for key,value := range m {
		fmt.Println(key,value)
	}

	sqrt:= func(x float64, y float64)float64{
		return math.Sqrt(x*x+y*y)
	}
	h:=sqrt(2,5)
	z:=compute(sqrt,5)

	printType(h)
	printType(z)

	
	Coordinate{5,8}.printCoord();

	abc := Coordinate{4, -4}
	abc.abs().printCoord()
	(&Coordinate{4, -4}).abs().printCoord()
	abc.printCoord()
	abc.x = -10
	abc.abs2().printCoord() // this doesnt retain the value in the abc variabe as we dont use pointer in abs2() hence to reform original value use pointer i.e Mutation 
	abc.printCoord()

	var inter interface{} = "Hello"
	_,ok := inter.(string)
	printType(ok)
	_,ok1:=inter.(float64)
	printType(ok1)
	temp := SliceInt{2,3,4,5,6}
	printType(temp.IndexOf(6))

}

type SliceInt []int

func (s SliceInt) IndexOf( x int ) int {
	for idx,value:= range s{
		if value==x{
			return idx
		}
	}
	return -1
}

func (s comparable) Index[T comparable] (  x int ) int {
	for i,v:= range s{
		if v==x{return i}
	}
	return -1
}

type Coordinate struct{
	x int ;
	y int;
}

func (c Coordinate) printCoord() {
	fmt.Println("The x value is ",c.x," y value is ",c.y)
}


func compute(fn func(float64,float64)float64,x float64) float64{
return fn(2,x)
}


type custom_type float64

func ( f custom_type) random() float64{
	return math.Pi

}

func (c *Coordinate) abs() Coordinate {
    if c.x < 0 {
        c.x *= -1
    }
    if c.y < 0 {
        c.y *= -1
    }
    return *c
}
func (c Coordinate) abs2() Coordinate {
    if c.x < 0 {
        c.x *= -1
    }
    if c.y < 0 {
        c.y *= -1
    }
    return c
}
