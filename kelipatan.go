package main
import "fmt"
func main(){
	var x, y int
	var selesai bool
	fmt.Scan(&x, &y)
	for selesai = false; !selesai; {
		x = x-y
		selesai = x <= 0
	}
	fmt.Println("x kelipatan y : ", x == 0)
}