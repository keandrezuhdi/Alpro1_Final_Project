package main
import "fmt"
func main() {
	// programnya mencatat berapa total commit yg dibuat setiap hari, selama sekian hari yg ditentukan.

	// perlu hitung total commit selama sekian hari itu brp, dan streak commit terlama selama sekian hari itu brp.
	var hari_commit, jumlah_commit, total_commit int // streak_terlama

	fmt.Scan(&hari_commit)
	fmt.Scan(&jumlah_commit)

	total_commit = jumlah_commit + 1

	for total_commit > hari_commit {
		fmt.Println("Iya")
	}

}