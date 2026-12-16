function konversi(km, m, cm : integer) -> integer
{ Fungsi mengembalikan hasil konversi ke dalam satuan sentimeter. }
    return km * 100000 + m * 100 + cm
end function

program KonversiJarak
kamus
    km, m, cm, hasil : integer
algoritma
    input(km, m, cm)
    hasil <- konversi(km, m, cm)
    output("Hasil konversi = ", hasil, " cm")
end program