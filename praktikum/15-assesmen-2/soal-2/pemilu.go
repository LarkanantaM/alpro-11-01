package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const NMAX int = 10

type kandidat struct {
	noUrut      int
	nama        string
	jumlahSuara int
}

type tabKandidat [NMAX]kandidat

var input = bufio.NewReader(os.Stdin)

func bacaBaris() string {
	baris, _ := input.ReadString('\n')
	return strings.TrimSpace(baris)
}

func inputData(T *tabKandidat, n int) {
	for i := 0; i < n; i++ {
		baris := bacaBaris()
		for baris == "" {
			baris = bacaBaris()
		}
		spasi := strings.Index(baris, " ")
		no, _ := strconv.Atoi(baris[:spasi])
		nama := strings.TrimSpace(baris[spasi+1:])

		T[i].noUrut = no
		T[i].nama = nama
		T[i].jumlahSuara = 0
	}
}

func hitungSuara(T *tabKandidat, n int, m int) {
	dibaca := 0
	for dibaca < m {
		baris := bacaBaris()
		if baris == "" {
			continue
		}
		bagian := strings.Fields(baris)
		for k := 0; k < len(bagian); k++ {
			pilih, _ := strconv.Atoi(bagian[k])
			for i := 0; i < n; i++ {
				if T[i].noUrut == pilih {
					T[i].jumlahSuara = T[i].jumlahSuara + 1
				}
			}
			dibaca = dibaca + 1
			if dibaca >= m {
				break
			}
		}
	}
}

func hitungPersen(suara int, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(suara) / float64(total) * 100
}

func cariPemenang(T tabKandidat, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].jumlahSuara > T[idx].jumlahSuara {
			idx = i
		}
	}
	return idx
}

func main() {
	var T tabKandidat
	var n, m int

	baris := bacaBaris()
	for baris == "" {
		baris = bacaBaris()
	}
	bagian := strings.Fields(baris)
	n, _ = strconv.Atoi(bagian[0])
	m, _ = strconv.Atoi(bagian[1])

	inputData(&T, n)
	hitungSuara(&T, n, m)

	fmt.Println("Hasil Pemilihan Umum")
	for i := 0; i < n; i++ {
		persen := hitungPersen(T[i].jumlahSuara, m)
		fmt.Printf("%d %s: %d (%.2f %%)\n", T[i].noUrut, T[i].nama, T[i].jumlahSuara, persen)
	}

	pemenang := cariPemenang(T, n)
	fmt.Printf("RT selanjutnya adalah %s\n", T[pemenang].nama)
}