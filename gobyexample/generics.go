package main 
import "fmt"
type human struct{
 name string 
 age int
}

type student struct{
	human
	class int //class aint a keyword....

}


func getIndex[ S []E , E comparable](s S , e E) int{
	for idx,i:=range s{
		if(i==e){
			return idx
		}
		
	}
	return -1
}

func printT(e any) {
	fmt.Printf("The value is %v of the data type %T",e,e)
}

func main(){
	fmt.Println(student{human{"Shreyank",43},56})

	slice := []int{2,3,4,5,6,6,7,6,5,4,3,3}
	fmt.Println(getIndex(slice,3))
	printT(slice)
}