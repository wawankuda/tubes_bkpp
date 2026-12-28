package main

import "fmt"

func main() {
	var nama, jawabMember, jawabTransaksi, keterangan, namaMenu string
	var menu, qty, harga, total int
	var diskon, totalBayar float64
	var isMember bool
	var huruf rune

	fmt.Println("=== WARUNG RASA ===")

	jawabTransaksi = "y"
	for jawabTransaksi == "y" || jawabTransaksi == "Y" {
		total = 0
		menu = 0

		nama = ""
		for nama == "" {
			fmt.Print("Nama pelanggan (tanpa spasi): ")
			fmt.Scanln(&nama)
		}

		jawabMember = ""
		for jawabMember == "" {
			fmt.Print("Member? (y/n): ")
			fmt.Scanln(&jawabMember)
		}

		if jawabMember == "y" || jawabMember == "Y" {
			isMember = true
			huruf = 'M'
			keterangan = "Member"
		} else {
			isMember = false
			huruf = 'B'
			keterangan = "Bukan Member"
		}

		fmt.Println("\nMenu: 1.Nasi Goreng(15k) | 2.Mie Goreng(12k) | 3.Ayam Geprek(18k) | 4.Es Teh(5k) | 5.Es Jeruk(7k) | 6.Selesai")

		for menu != 6 {
			menu = 0
			qty = 0

			fmt.Print("\nPilih menu (1-6): ")
			fmt.Scanln(&menu)

			if menu == 1 {
				namaMenu = "Nasi Goreng"
				harga = 15000
			} else if menu == 2 {
				namaMenu = "Mie Goreng"
				harga = 12000
			} else if menu == 3 {
				namaMenu = "Ayam Geprek"
				harga = 18000
			} else if menu == 4 {
				namaMenu = "Es Teh"
				harga = 5000
			} else if menu == 5 {
				namaMenu = "Es Jeruk"
				harga = 7000
			} else if menu != 6 {
				fmt.Println("Menu tidak valid!")
				continue
			}

			if menu != 6 {
				fmt.Print("Jumlah: ")
				fmt.Scanln(&qty)
				if qty <= 0 {
					fmt.Println("Jumlah harus lebih dari 0!")
					continue
				}

				total += harga * qty
				fmt.Printf("-> %s x%d\n", namaMenu, qty)
			}
		}

		if isMember {
			diskon = float64(total) * 0.1
		} else {
			diskon = 0
		}
		totalBayar = float64(total) - diskon

		fmt.Println("\n--- RINGKASAN ---")
		fmt.Printf("Pelanggan : %s (%c - %s)\n", nama, huruf, keterangan)
		fmt.Printf("Total     : %d\n", total)
		fmt.Printf("Diskon    : %.0f\n", diskon)
		fmt.Printf("Bayar     : %.0f\n", totalBayar)

		fmt.Print("\nTransaksi baru? (y/n): ")
		fmt.Scanln(&jawabTransaksi)
	}

	fmt.Println("Terima kasih!")
}
