package main
import "fmt"
func main(){
	var kata string
	var jumlahPerulangan int
	var count int
	var selesai bool

	fmt.Scan(&kata)
	fmt.Scan(&jumlahPerulangan)

	for selesai = false; !selesai; {
		fmt.Println(kata)
		count++
		selesai = count >= jumlahPerulangan
	}
}