package main
import "fmt"
func main(){
	var bilangan float64
	var batasAtas, total int
	var selesai bool

	fmt.Scan(&bilangan)

	batasAtas = int(bilangan)
	if bilangan > float64(batasAtas) {
		batasAtas = batasAtas + 1
	}

	total = 0
	selesai = false
	for selesai = false; !selesai; {
		total = total + 1
		fmt.Println(total)
		selesai = total >= batasAtas
	}
}