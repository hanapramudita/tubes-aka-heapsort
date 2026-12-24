package main

import (
	"fmt"
	"image/color"
	"log"
	"time"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

// Fungsi untuk mengukur waktu eksekusi (dalam milidetik)
func ukurWaktu(data []RankItem, fungsiSort func([]RankItem)) float64 {
	salinan := make([]RankItem, len(data))
	copy(salinan, data)

	mulai := time.Now()
	fungsiSort(salinan)
	durasi := time.Since(mulai)

	return float64(durasi.Nanoseconds()) / 1e6
}

func buatGrafik(titikIter, titikRec plotter.XYs) {
	p := plot.New()
	p.Title.Text = "Perbandingan Running Time Heap Sort (MovieLens 20M)"
	p.X.Label.Text = "Ukuran Input (n)"
	p.Y.Label.Text = "Running Time (ms)"

	lineIter, err := plotter.NewLine(titikIter)
	if err != nil {
		log.Fatal(err)
	}
	lineIter.Color = color.RGBA{B: 255, A: 255}
	lineIter.Width = vg.Points(2)

	lineRec, err := plotter.NewLine(titikRec)
	if err != nil {
		log.Fatal(err)
	}
	lineRec.Color = color.RGBA{R: 255, A: 255}
	lineRec.Width = vg.Points(2)

	p.Add(lineIter, lineRec)
	p.Legend.Add("Iteratif", lineIter)
	p.Legend.Add("Rekursif", lineRec)

	// Simpan ke file PNG
	namaFile := fmt.Sprintf("grafik_heapsort_%s.png", time.Now().Format("20060102_150405"))
	if err := p.Save(8*vg.Inch, 5*vg.Inch, namaFile); err != nil {
		panic(err)
	}
	fmt.Println("Grafik berhasil disimpan sebagai:", namaFile)

}

func main() {
	namaFile := "dataset/rating.csv"
	kolomIndex := 0 // 0 = userId, 1 = movieId

	items, err := bacaDataset(namaFile, kolomIndex)
	if err != nil {
		log.Fatalf("gagal membaca dataset: %v", err)
	}
	fmt.Printf("Total ID unik terbaca: %d\n\n", len(items))

	daftarN := []int{10, 100, 1000, 5000, 10000, 50000, 100000}

	titikIter := make(plotter.XYs, 0, len(daftarN))
	titikRec := make(plotter.XYs, 0, len(daftarN))

	fmt.Printf("%-12s | %-18s | %-18s\n", "Ukuran (n)", "Iteratif (ms)", "Rekursif (ms)")
	fmt.Println("-------------------------------------------------------")

	for _, n := range daftarN {
		if n > len(items) {
			break
		}
		potongan := items[:n]
		tIter := ukurWaktu(potongan, heapSortIteratif)
		tRec := ukurWaktu(potongan, heapSortRekursif)

		fmt.Printf("%-12d | %-18.4f | %-18.4f\n", n, tIter, tRec)

		titikIter = append(titikIter, plotter.XY{X: float64(n), Y: tIter})
		titikRec = append(titikRec, plotter.XY{X: float64(n), Y: tRec})
	}

	buatGrafik(titikIter, titikRec)
}
