package main
import "fmt"
func main(){
	var bilangan int
	var isPositif bool

	for isPositif = false; !isPositif; {
		fmt.Scan(&bilangan)
		isPositif = bilangan > 0 
	}

	fmt.Println("bilangan", bilangan, "merupakan bilangan bulat positif")
}