package main

func rapikanHeapIteratif(data []RankItem, n int, induk int) {
	for {
		terkecil := induk
		kiri := 2*induk + 1
		kanan := 2*induk + 2

		if kiri < n && data[kiri].RatingCount < data[terkecil].RatingCount {
			terkecil = kiri
		}

		if kanan < n && data[kanan].RatingCount < data[terkecil].RatingCount {
			terkecil = kanan
		}

		if terkecil == induk {
			break
		}

		data[induk], data[terkecil] = data[terkecil], data[induk]

		induk = terkecil
	}
}

func heapSortIteratif(data []RankItem) {
	n := len(data)

	for i := n/2 - 1; i >= 0; i-- {
		rapikanHeapIteratif(data, n, i)
	}

	for i := n - 1; i > 0; i-- {
		data[0], data[i] = data[i], data[0]
		rapikanHeapIteratif(data, i, 0)
	}
}
