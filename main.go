package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"github.com/olekukonko/tablewriter"
)

type Products struct {
	id int
	name string
	price float64
	brand string
}

// fungsi untuk clear screen
func ClearScreen() {
	fmt.Print("\033[H\033[2J") 
}

// fungsi add products
func addProducts(p *Products) any {
	return p.name
}

func main() {
	
	// var product Products
	ClearScreen()
	fmt.Println("Selamat Datang Di Dashboard!")
	laptop := []Products{
		{ id: 1, name: "Laptop", price: 750000, brand: "TECHNO"},
	}
	addProducts(&laptop[0])
	
for {
	table := tablewriter.NewTable(os.Stdout)
	var UserCommand string
	var NamaToko string = "Toko Laptop"
	lastID := 1
	
	
	// input
	fmt.Print("Admin : ")
	fmt.Scan(&UserCommand)
	UserCommand = strings.ToLower(UserCommand)

	// logic input
	switch UserCommand {
		case "list":
		ClearScreen()

		if len(laptop) == 0 {
			fmt.Println("Produk Kosong!")
		} else {
			fmt.Println("List Produk", NamaToko)
				table.Header([]string{ "ID", "Kategori", "Harga", "Brand" })
				var data [][]string

				for _, item := range laptop {
					row := []string{
						strconv.Itoa(item.id),
						item.name,
						fmt.Sprintf("%.0f", item.price),
						item.brand,
					}
					data = append(data, row)
				}
		table.Bulk(data)
		table.Render()
		}

		case "add":
		var name string
		var price float64
		var brand string

		fmt.Print("Masukan nama barang : ")
		fmt.Scan(&name)

		fmt.Print("Masukan harga barang : ")
		fmt.Scan(&price)

		fmt.Print("Masukan brand barang : ")
		fmt.Scan(&brand)

		lastID++
		newLaptop := Products{
						id:    lastID,
						name:  name,
						price: price,
						brand: strings.ToUpper(brand),
					}
					laptop = append(laptop, newLaptop)
					
					ClearScreen()
					fmt.Printf("Produk '%s' Berhasil Ditambahkan!\n\n", name)

	    case "delete":
					ClearScreen()
					var idTarget int
					fmt.Print("Masukan ID barang : ")
					fmt.Scan(&idTarget)

					Findex := -1

					for index, item := range laptop {
						if item.id == idTarget {
							Findex = index
						}
					}
				if Findex == -1 {
					fmt.Printf("gagal menghapus barang!\n")
					ClearScreen()
				} else {
					delName := laptop[Findex].name
					laptop = append(laptop[:Findex], laptop[Findex+1])
					ClearScreen()
					fmt.Printf("Suksess menghapus product '%s'\n", delName)
				}
		
		case "exit":
		ClearScreen()
		fmt.Println("Goodbye, Admin!")
		return 
		
		default:
		ClearScreen()
		fmt.Println("Perintah Tak Valid!\n List Perintah : \n 'List' 'Add' 'Delete'\n")
	}
}
}