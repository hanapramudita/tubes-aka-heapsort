package main

import (
	"encoding/csv"
	"os"
	"strconv"
)

type RankItem struct {
	ID          int
	RatingCount int
}

func bacaDataset(namaFile string, kolomIndex int) ([]RankItem, error) {
	file, err := os.Open(namaFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	_, _ = reader.Read()

	hitung := make(map[int]int)
	for {
		baris, err := reader.Read()
		if err != nil {
			break
		}
		id, _ := strconv.Atoi(baris[kolomIndex])
		hitung[id]++
	}

	hasil := make([]RankItem, 0, len(hitung))
	for id, total := range hitung {
		hasil = append(hasil, RankItem{ID: id, RatingCount: total})
	}
	return hasil, nil
}