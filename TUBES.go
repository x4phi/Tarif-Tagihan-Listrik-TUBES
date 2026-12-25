//Golongan 450 VA: Tarif listrik Rp415 per kWh.
//Golongan 900 VA: Tarif listrik Rp605 per kWh.
//Golongan 1300 VA: Tarif listrik Rp1.444,70 per kWh.
//Golongan 2200 VA: Tarif listrik Rp1.444,70 per kWh.
//Subsidi 450 VA: Mendapat potongan sebesar 50% dari biaya listrik.
//Subsidi 900 VA: Mendapat potongan sebesar 25% dari biaya listrik.
//Subsidi 1300 VA dan 2200 VA: Tidak mendapatkan subsidi.
//Denda keterlambatan: Rp10.000 jika terlambat membayar, berapa pun jumlah harinya (dikenakan satu kali, bukan per hari).
//Total tagihan: Biaya listrik dikurangi subsidi, kemudian ditambah denda.


package main

import "fmt"

func main() {
    var nama string
    var golongan int
    var pemakaian int
    var telat int

    var tarif float64
    var biaya float64
    var subsidi float64
    var denda float64
    var total float64

    fmt.Println("====================================")
    fmt.Println("   APLIKASI TAGIHAN LISTRIK RUMAH")
    fmt.Println("====================================")

    // Input data pelanggan
    fmt.Print("Masukkan nama pelanggan: ")
    fmt.Scan(&nama)

    fmt.Println("\nPilih Golongan Pelanggan:")
    fmt.Println("1. Golongan 450 VA")
    fmt.Println("2. Golongan 900 VA")
    fmt.Println("3. Golongan 1300 VA")
    fmt.Println("4. Golongan 2200 VA")

    fmt.Println("Masukkan golongan (1-4): ")
    fmt.Scan(&golongan)

    fmt.Println("Masukkan pemakaian listrik (kWh): ")
    fmt.Scan(&pemakaian)

    fmt.Println("Masukkan jumlah hari keterlambatan (Bentuk Nomor): ")
    fmt.Scan(&telat)

    // Menentukan tarif berdasarkan golongan
    switch golongan {
    case 1:
        tarif = 415
    case 2:
        tarif = 605
    case 3:
        tarif = 1444.70
    case 4:
        tarif = 1444.70
    default:
        fmt.Println("Golongan tidak valid!")
        return
    }

    // Menghitung biaya listrik
    biaya = float64(pemakaian) * tarif

    // Menghitung subsidi
    if golongan == 1 {
        subsidi = biaya * 0.50
    } else if golongan == 2 {
        subsidi = biaya * 0.25
    } else {
        subsidi = 0
    }

    // Menghitung denda keterlambatan
    if telat > 0 {
        denda = 10000
    } else {
        denda = 0
    }

    // Menghitung total tagihan
    total = biaya - subsidi + denda

    // Menampilkan hasil
    fmt.Println("\n====================================")
    fmt.Println("         RINCIAN TAGIHAN")
    fmt.Println("====================================")

    fmt.Println("Nama Pelanggan :", nama)
    fmt.Println("Golongan       :", golongan)
    fmt.Println("Pemakaian      :", pemakaian, "kWh")
    fmt.Printf("Tarif per kWh  : Rp %.2f\n", tarif)
    fmt.Printf("Biaya listrik  : Rp %.2f\n", biaya)
    fmt.Printf("Subsidi        : Rp %.2f\n", subsidi)
    fmt.Printf("Denda          : Rp %.2f\n", denda)

    fmt.Println("------------------------------------")
    fmt.Printf("Total Tagihan  : Rp %.2f\n", total)
    fmt.Println("====================================")
}