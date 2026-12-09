package main
import "fmt"
func main(){
	var bilangan, jumlahDigit int
	var selesai bool

	fmt.Scan(&bilangan)

	jumlahDigit = 0
	for selesai = false; !selesai; {
		jumlahDigit++
		bilangan = bilangan / 10
		selesai = bilangan == 0
	}

	fmt.Println(jumlahDigit)
}