# Aplikasi Tagihan Listrik Rumah

Program ini merupakan aplikasi sederhana berbasis Golang (Go) untuk menghitung tagihan listrik rumah berdasarkan golongan pelanggan, jumlah pemakaian listrik, subsidi, dan keterlambatan pembayaran.

Program ini dibuat sebagai tugas pemrograman untuk menerapkan konsep dasar bahasa Go, seperti variabel, input/output, percabangan (`if-else`), dan seleksi kondisi (`switch`).

## Fitur Program

* **Input nama pelanggan:** Memasukkan nama pelanggan.
* **Pilih golongan listrik:** Memilih golongan listrik pelanggan.
* **Input pemakaian:** Memasukkan jumlah pemakaian listrik dalam kWh.
* **Menghitung biaya listrik:** Menghitung biaya berdasarkan tarif per golongan.
* **Menghitung subsidi:** Menghitung subsidi sesuai golongan pelanggan.
* **Menghitung denda:** Menghitung denda keterlambatan pembayaran.
* **Menampilkan tagihan:** Menampilkan rincian dan total tagihan listrik.

## Ketentuan Tarif Listrik

| Golongan | Tarif per kWh | Subsidi |
| :--- | :--- | :--- |
| 450 VA | Rp415,00 | 50% |
| 900 VA | Rp605,00 | 25% |
| 1300 VA | Rp1.444,70 | 0% |
| 2200 VA | Rp1.444,70 | 0% |

## Ketentuan Denda

* Pelanggan yang terlambat membayar dikenakan denda sebesar **Rp10.000**.
* Denda hanya dikenakan satu kali, tanpa memperhitungkan jumlah hari keterlambatan.
* Jika tidak terlambat membayar, pelanggan tidak dikenakan denda.

## Rumus Perhitungan

### 1. Biaya Listrik

```text
Biaya Listrik = Pemakaian (kWh) × Tarif per kWh
```

### 2. Subsidi

* **Golongan 450 VA:** Biaya Listrik × 50%
* **Golongan 900 VA:** Biaya Listrik × 25%
* **Golongan 1300 VA dan 2200 VA:** Rp0

### 3. Denda Keterlambatan

* **Jika terlambat:** Rp10.000
* **Jika tidak terlambat:** Rp0

### 4. Total Tagihan

```text
Total Tagihan = Biaya Listrik - Subsidi + Denda
```

## Teknologi yang Digunakan

* **Bahasa Pemrograman:** Go (Golang)
* **Library:** `fmt` (untuk input dan output)
* **IDE/Editor:** Visual Studio Code, GoLand, atau editor lainnya.

## Cara Menjalankan Program

### 1. Pastikan Golang sudah terinstal

Periksa instalasi Go melalui terminal:

```bash
go version
```

### 2. Clone Repository

```bash
git clone [https://github.com/USERNAME/NAMA-REPOSITORY.git](https://github.com/USERNAME/NAMA-REPOSITORY.git)
```

### 3. Masuk ke Direktori Repository

```bash
cd NAMA-REPOSITORY
```

### 4. Jalankan Program

```bash
go run main.go
```

## Contoh Penggunaan

```text
====================================
   APLIKASI TAGIHAN LISTRIK RUMAH
====================================
Masukkan nama pelanggan: Budi

Pilih Golongan Pelanggan:
1. Golongan 450 VA
2. Golongan 900 VA
3. Golongan 1300 VA
4. Golongan 2200 VA
Masukkan golongan (1-4):
1
Masukkan pemakaian listrik (kWh):
100
Masukkan jumlah hari keterlambatan (Bentuk Nomor):
0

====================================
         RINCIAN TAGIHAN
====================================
Nama Pelanggan : Budi
Golongan       : 1
Pemakaian      : 100 kWh
Tarif per kWh  : Rp 415.00
Biaya listrik  : Rp 41500.00
Subsidi        : Rp 20750.00
Denda          : Rp 0.00
------------------------------------
Total Tagihan  : Rp 20750.00
====================================
```

## Konsep Pemrograman yang Diterapkan

| Konsep | Penerapan |
| :--- | :--- |
| Variabel | Menyimpan nama, golongan, pemakaian, tarif, dan tagihan |
| Input | Menggunakan `fmt.Scan()` |
| Output | Menggunakan `fmt.Println()` dan `fmt.Printf()` |
| Tipe Data | `string`, `int`, dan `float64` |
| Percabangan | Menggunakan `if-else` untuk menghitung subsidi dan denda |
| Seleksi Kondisi | Menggunakan `switch-case` untuk menentukan tarif |
| Operasi Aritmatika | Perkalian, pengurangan, dan penjumlahan untuk menghitung tagihan |

## Tujuan Pembelajaran

Melalui pembuatan program ini, diharapkan dapat:

* Memahami penggunaan variabel dan tipe data pada Golang.
* Memahami proses input dan output.
* Menerapkan percabangan dan seleksi kondisi.
* Mengimplementasikan operasi aritmatika dalam sebuah program.
* Membuat program sederhana untuk menyelesaikan permasalahan dalam kehidupan sehari-hari.

## Penutup

Aplikasi Tagihan Listrik Rumah merupakan program sederhana yang dirancang untuk membantu menghitung biaya listrik pelanggan berdasarkan golongan, pemakaian, subsidi, dan denda keterlambatan.

Program ini juga menjadi sarana pembelajaran dasar pemrograman menggunakan bahasa Go (Golang).

Dibuat untuk memenuhi tugas pemrograman menggunakan bahasa Golang.
