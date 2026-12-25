# Analisis Perbandingan Heap Sort Iteratif dan Rekursif

Repository ini merupakan implementasi algoritma **Heap Sort** menggunakan bahasa pemrograman Go (Golang). Program dibuat untuk membandingkan performa algoritma Heap Sort dengan pendekatan iteratif dan rekursif berdasarkan ukuran input yang berbeda.

Dataset yang digunakan adalah **MovieLens 20M**, dengan data rating yang diolah untuk menghitung jumlah rating pada setiap ID. Hasil pengolahan tersebut kemudian diurutkan menggunakan algoritma Heap Sort.

## Deskripsi Proyek

Proyek ini bertujuan untuk menganalisis dan membandingkan efisiensi dua pendekatan implementasi algoritma Heap Sort, yaitu:

1. **Heap Sort Iteratif**: Menggunakan perulangan (`for`) untuk melakukan proses heapify.
2. **Heap Sort Rekursif**: Menggunakan pemanggilan fungsi secara rekursif untuk melakukan proses heapify.

Kedua algoritma menggunakan struktur **Min Heap** untuk proses pengurutan. Hasil akhirnya berupa data yang terurut secara ascending berdasarkan jumlah rating (`RatingCount`).

## Teknologi yang Digunakan

- **Bahasa Pemrograman:** Go (Golang)
- **Algoritma:** Heap Sort
- **Struktur Data:** Min Heap
- **Dataset:** MovieLens 20M
- **Library Grafik:** Gonum Plot

## Struktur Repository

```text
tubes-aka-heapsort/
│
├── dataset/
│   └── rating.csv
│
├── .gitignore
├── data.go
├── go.mod
├── go.sum
├── heapsort_iterative.go
├── heapsort_recursive.go
├── main.go
└── grafik_heapsort.png
```

**Penjelasan File:**

| File/Folder | Keterangan |
|---|---|
| `dataset/` | Folder penyimpanan dataset MovieLens 20M. |
| `.gitignore` | Mengatur file dan folder yang tidak disertakan dalam Git. |
| `data.go` | Membaca dataset CSV dan menghitung jumlah rating berdasarkan ID. |
| `heapsort_iterative.go` | Implementasi Heap Sort menggunakan pendekatan iteratif. |
| `heapsort_recursive.go` | Implementasi Heap Sort menggunakan pendekatan rekursif. |
| `main.go` | Program utama yang menyediakan menu interaktif, pengujian, dan pembuatan grafik. |
| `go.mod` | Mengelola module dan dependensi Go. |
| `go.sum` | Menyimpan checksum dependensi Go. |
| `grafik_heapsort.png` | Hasil visualisasi perbandingan running time kedua algoritma. |

## Cara Kerja Program

### 1. Membaca Dataset

Program membaca file `rating.csv` menggunakan package `encoding/csv`.

Data kemudian dikelompokkan berdasarkan ID. Setiap ID dihitung jumlah kemunculannya sehingga menghasilkan dua atribut:

- `ID`: Identitas pengguna atau item berdasarkan kolom yang dipilih.
- `RatingCount`: Jumlah rating yang dimiliki oleh ID tersebut.

Hasil pengolahan disimpan dalam struktur data `RankItem`.

### 2. Heap Sort Iteratif

Implementasi iteratif menggunakan fungsi `rapikanHeapIteratif()` untuk mempertahankan properti Min Heap.

Proses heapify dilakukan menggunakan perulangan hingga posisi elemen induk dan anak memenuhi properti heap.

### 3. Heap Sort Rekursif

Implementasi rekursif menggunakan fungsi `rapikanHeapRekursif()`.

Apabila ditemukan anak dengan nilai lebih kecil daripada induknya, posisi kedua elemen ditukar. Selanjutnya, fungsi dipanggil kembali pada subtree yang mengalami perubahan.

### 4. Perbandingan Running Time

Program menguji kedua algoritma menggunakan beberapa ukuran input:

- 10 data
- 100 data
- 1.000 data
- 5.000 data
- 10.000 data
- 50.000 data
- 100.000 data

Waktu eksekusi masing-masing algoritma diukur menggunakan package `time` dan ditampilkan dalam satuan milidetik (ms).

### 5. Visualisasi Grafik

Program menggunakan library Gonum Plot untuk menghasilkan grafik perbandingan running time Heap Sort Iteratif dan Rekursif.

Grafik disimpan secara otomatis dalam file `grafik_heapsort.png`.

## Instalasi dan Cara Menjalankan

### Prasyarat

Pastikan perangkat sudah memiliki:

- Go (Golang) versi 1.25.1 atau kompatibel.
- Git.
- Dataset MovieLens 20M.

### 1. Clone Repository

```bash
git clone https://github.com/USERNAME/tubes-aka-heapsort.git
```

Masuk ke direktori proyek:

```bash
cd tubes-aka-heapsort
```

### 2. Siapkan Dataset

Unduh dataset MovieLens 20M dan letakkan file `rating.csv` di dalam folder `dataset/`.

Pastikan struktur folder menjadi:

```text
dataset/
└── rating.csv
```

### 3. Instalasi Dependensi

Jalankan perintah:

```bash
go mod tidy
```

### 4. Jalankan Program

Gunakan perintah:

```bash
go run .
```

## Menu Program

Setelah program dijalankan, akan muncul menu utama berikut:

```text
=== MENU UTAMA: HEAP SORT MOVIELENS 20M ===
1. Jalankan Heap Sort Iteratif
2. Jalankan Heap Sort Rekursif
3. Bandingkan Keduanya (Tabel + Grafik Otomatis)
0. Keluar

Pilih menu:
```

**Keterangan Menu:**

| Menu | Fungsi |
|---|---|
| 1 | Menjalankan Heap Sort Iteratif berdasarkan ukuran input yang dimasukkan. |
| 2 | Menjalankan Heap Sort Rekursif berdasarkan ukuran input yang dimasukkan. |
| 3 | Membandingkan running time kedua algoritma dalam bentuk tabel dan grafik. |
| 0 | Mengakhiri program. |

## Output Program

Ketika memilih menu perbandingan, program akan menampilkan tabel hasil pengujian running time.

Contoh format output:

```text
=== TABEL PERBANDINGAN RUNNING TIME ===

Ukuran (n) | Iteratif (ms) | Rekursif (ms)
-----------------------------------------
10         | ...
100        | ...
1000       | ...
5000       | ...
10000      | ...
50000      | ...
100000     | ...
-----------------------------------------
```

Nilai waktu eksekusi akan berbeda-beda bergantung pada spesifikasi perangkat dan kondisi saat program dijalankan.

Selain tabel, program juga menghasilkan grafik:

**grafik_heapsort.png**

Grafik tersebut memperlihatkan perbandingan waktu eksekusi Heap Sort Iteratif dan Rekursif berdasarkan ukuran input.

## Kompleksitas Algoritma

Secara teoritis, kedua implementasi Heap Sort memiliki kompleksitas waktu yang sama.

| Proses | Kompleksitas |
|---|---|
| Build Heap | O(n) |
| Heapify | O(log n) |
| Heap Sort | O(n log n) |
| Best Case | O(n log n) |
| Average Case | O(n log n) |
| Worst Case | O(n log n) |

Perbedaan utama kedua implementasi terletak pada mekanisme pemanggilan fungsi saat proses heapify:

- **Iteratif:** Menggunakan perulangan tanpa pemanggilan fungsi rekursif.
- **Rekursif:** Menggunakan pemanggilan fungsi secara berulang pada subtree.

Perbandingan running time dilakukan untuk mengetahui bagaimana perbedaan pendekatan tersebut memengaruhi performa dalam praktik.

## Pengembang

Proyek ini dibuat sebagai bagian dari **Tugas Besar Analisis dan Kompleksitas Algoritma (AKA)**.

- **Topik:** Perbandingan Heap Sort Iteratif dan Rekursif
- **Bahasa:** Go (Golang)
- **Dataset:** MovieLens 20M

---

**Catatan:** Dataset MovieLens 20M tidak disertakan dalam repository karena ukuran file yang besar. Pengguna perlu mengunduh dataset secara terpisah sebelum menjalankan program.

## Anggota Kelompok

- Hana Pramudita Budiarjo
- Isna Sabrina Iftinan
