package main

import (
	"fmt"
	"time"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/plotutil"
	"gonum.org/v1/plot/vg"
)

func main() {
	data, err := bacaDataset("dataset/rating.csv", 0)
	if err != nil {
		fmt.Println("gagal membaca dataset:", err)
		return
	}
	fmt.Printf("berhasil memuat %d data unik.\n\n", len(data))

	for {
		fmt.Println("=== MENU UTAMA: HEAP SORT MOVIELENS 20M ===")
		fmt.Println("1. Jalankan Heap Sort Iteratif")
		fmt.Println("2. Jalankan Heap Sort Rekursif")
		fmt.Println("3. Bandingkan Keduanya (Tabel + Grafik Otomatis)")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")

		var pilihan int
		fmt.Scan(&pilihan)

		if pilihan == 0 {
			fmt.Println("Selesai.")
			break
		}
		if pilihan == 1 || pilihan == 2 {
			var n int
			fmt.Printf("Masukkan ukuran input n (1 - %d): ", len(data))
			fmt.Scan(&n)
			if n <= 0 || n > len(data) {
				fmt.Print("Ukuran n tidak valid!\n\n")
				continue
			}

			salinan := make([]RankItem, n)
			copy(salinan, data[:n])

			start := time.Now()
			if pilihan == 1 {
				heapSortIteratif(salinan)
				fmt.Printf("[Iteratif] Selesai mengurutkan n=%d dalam %.4f ms\n\n", n, float64(time.Since(start).Microseconds())/1000.0)
			} else {
				heapSortRekursif(salinan)
				fmt.Printf("[Rekursif] Selesai mengurutkan n=%d dalam %.4f ms\n\n", n, float64(time.Since(start).Microseconds())/1000.0)
			}
			fmt.Println("Contoh 5 hasil teratas:")
			limit := 5
			if n < limit {
				limit = n
			}
			for i := 0; i < limit; i++ {
				fmt.Printf("%d. %+v\n", i+1, salinan[i])
			}
			fmt.Println()

		} else if pilihan == 3 {
			size := []int{10, 100, 1000, 5000, 10000, 50000, 100000}

			var iterTimes []float64
			var recTimes []float64
			var validSizes []int

			fmt.Println("\n=== TABEL PERBANDINGAN RUNNING TIME ===")
			fmt.Printf("%-10s | %-15s | %-15s\n", "Ukuran (n)", "Iteratif (ms)", "Rekursif (ms)")
			fmt.Println("-------------------------------------------------------")

			for _, n := range size {
				if n > len(data) {

				}
				validSizes = append(validSizes, n)

				dataIter := make([]RankItem, n)
				copy(dataIter, data[:n])
				startIter := time.Now()
				heapSortIteratif(dataIter)
				durIter := float64(time.Since(startIter).Microseconds()) / 1000.0
				iterTimes = append(iterTimes, durIter)

				dataRec := make([]RankItem, n)
				copy(dataRec, data[:n])
				startRec := time.Now()
				heapSortRekursif(dataRec)
				durRec := float64(time.Since(startRec).Microseconds()) / 1000.0
				recTimes = append(recTimes, durRec)

				fmt.Printf("| %-10d | %-15.4f | %-15.4f |\n", n, durIter, durRec)
			}
			fmt.Print("--------------------------------------------------\n\n")

			buatGrafik(validSizes, iterTimes, recTimes, "grafik_heapsort.png")
			fmt.Print("Grafik perbandingan running time telah disimpan sebagai 'grafik_heapsort.png'\n\n")

		} else {
			fmt.Println("Pilihan tidak valid!")
		}
	}
}

func buatGrafik(sizes []int, iterTimes, recTimes []float64, filename string) {
	p := plot.New()
	p.Title.Text = "Perbandingan Running Time Heap Sort (Iteratif vs Rekursif)"
	p.X.Label.Text = "Ukuran Input (n)"
	p.Y.Label.Text = "Waktu Eksekusi (ms)"

	iterPts := make(plotter.XYs, len(sizes))
	recPts := make(plotter.XYs, len(sizes))
	for i := range sizes {
		iterPts[i].X = float64(sizes[i])
		iterPts[i].Y = iterTimes[i]
		recPts[i].X = float64(sizes[i])
		recPts[i].Y = recTimes[i]
	}

	_ = plotutil.AddLinePoints(p,
		"Iteratif", iterPts,
		"Rekursif", recPts,
	)

	if err := p.Save(6*vg.Inch, 4*vg.Inch, filename); err != nil {
		fmt.Println("Gagal menyimpan grafik:", err)
	}
}
