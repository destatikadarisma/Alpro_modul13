package main
import "fmt"
func main(){
	var target, donasi, totalDonasi, jumlahDonatur int
	var selesai bool

	fmt.Scan(&target)

	totalDonasi = 0
	jumlahDonatur = 0
	selesai = totalDonasi >= target

	if !selesai {
		for selesai = false; !selesai; {
			fmt.Scan(&donasi)
			totalDonasi = totalDonasi + donasi
			jumlahDonatur = jumlahDonatur + 1
			fmt.Println("Donatur", jumlahDonatur, ": Menyumbang", donasi, ". Total terkumpul:", totalDonasi)
			selesai = totalDonasi >= target
		}
	}

	fmt.Println("Target tercapai! Total donasi:", totalDonasi, "dari", jumlahDonatur, "donatur.")
}