package main

import (
	"fmt"
	"log"
	"time"
)

func ukurWaktu(data []RankItem, fungsiSort func([]RankItem)) float64 {
	salinan := make([]RankItem, len(data))
	copy(salinan, data)

	mulai := time.Now()
	fungsiSort(salinan)
	durasi := time.Since(mulai)

	return float64(durasi.Nanoseconds()) / 1e6 // konversi ke milidetik (ms)
}

func main() {
	namaFile := "dataset/rating.csv"
	kolomIndex := 0

	items, err := bacaDataset(namaFile, kolomIndex)
	if err != nil {
		log.Fatalf("gagal membaca dataset: %v", err)
	}
	fmt.Printf("Total ID unik terbaca: %d\n\n", len(items))

	daftarN := []int{10, 100, 1000, 5000, 10000, 50000, 100000}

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
	}
}
