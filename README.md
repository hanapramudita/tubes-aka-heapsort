# Implementasi Algoritma Heap Sort

## Deskripsi Proyek

Proyek ini merupakan implementasi algoritma **Heap Sort Iteratif dan Heap Sort Rekursif** menggunakan bahasa pemrograman Go. Proyek dibuat untuk menganalisis dan membandingkan kinerja kedua pendekatan Heap Sort berdasarkan waktu eksekusi (*running time*).

Pengujian dilakukan menggunakan dataset MovieLens 20M dengan menghitung jumlah rating yang diberikan oleh setiap pengguna (*user activity*). Data kemudian digunakan sebagai masukan untuk proses pengurutan menggunakan kedua algoritma.

## Teknologi yang Digunakan

- **Bahasa Pemrograman:** Go
- **Versi Go:** 1.25.1
- **Dataset:** MovieLens 20M
- **Algoritma:** Heap Sort Iteratif dan Heap Sort Rekursif

## Struktur Proyek

```text
tubes-aka-heapsort/
│
├── dataset/
│   └── rating.csv
│
├── .gitignore
├── go.mod
├── README.md
├── data.go
├── main.go
├── heapsort_iterative.go
└── heapsort_recursive.go
```

**Catatan:** Folder `dataset/` dan file CSV tidak disertakan dalam repository GitHub karena telah dikecualikan melalui `.gitignore`.

## Dataset

Dataset yang digunakan adalah MovieLens 20M. Program membaca file `rating.csv` yang berisi data aktivitas pemberian rating oleh pengguna terhadap film.

Kolom yang digunakan dalam pengolahan data adalah:

- `userId`: ID pengguna.
- `movieId`: ID film.
- `rating`: nilai rating.
- `timestamp`: waktu pemberian rating.

Pada implementasi saat ini, program menggunakan kolom `userId` untuk menghitung jumlah rating yang diberikan oleh setiap pengguna.

File dataset harus ditempatkan pada direktori:

```text
dataset/rating.csv
```

### Cara Menyiapkan Dataset

1. Unduh dataset MovieLens 20M.
2. Ekstrak file dataset.
3. Ambil file `rating.csv`.
4. Buat folder `dataset` pada direktori utama proyek jika belum tersedia.
5. Letakkan `rating.csv` di dalam folder tersebut.

## Implementasi Algoritma

Proyek ini mengimplementasikan dua pendekatan Heap Sort:

### 1. Heap Sort Iteratif

Heap Sort Iteratif menggunakan perulangan untuk melakukan proses penyesuaian struktur heap (*heapify*).

Fungsi utama:
- `rapikanHeapIteratif()`
- `heapSortIteratif()`

### 2. Heap Sort Rekursif

Heap Sort Rekursif menggunakan pemanggilan fungsi secara berulang (*recursion*) untuk menyesuaikan struktur heap.

Fungsi utama:
- `rapikanHeapRekursif()`
- `heapSortRekursif()`

## Pengujian dan Pengukuran Waktu

Pengukuran waktu eksekusi dilakukan menggunakan fungsi `ukurWaktu()` dengan memanfaatkan package `time` pada Go.

Pengujian dilakukan pada beberapa ukuran data berikut:

| Ukuran Data (n) |
|---:|
| 10 |
| 100 |
| 1.000 |
| 5.000 |
| 10.000 |
| 50.000 |
| 100.000 |

Waktu eksekusi kedua algoritma diukur dalam satuan milidetik (ms). Sebelum proses pengurutan, data disalin terlebih dahulu agar kedua algoritma memperoleh masukan yang sama.

## Cara Menjalankan Program

Pastikan Go versi 1.25.1 telah terpasang dan dataset sudah ditempatkan pada direktori yang sesuai.

Jalankan perintah berikut melalui terminal pada direktori utama proyek:

```bash
go run .
```

Program akan membaca dataset, menghitung jumlah ID pengguna yang unik, kemudian menampilkan perbandingan waktu eksekusi Heap Sort Iteratif dan Heap Sort Rekursif untuk setiap ukuran data yang tersedia.

## Anggota Kelompok

- Hana Pramudita Budiarjo
- Isna Sabrina Iftinan
