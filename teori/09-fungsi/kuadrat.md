function jumlahKuadrat(N : integer) -> integer
{ Fungsi mengembalikan hasil penjumlahan 1^2 + 2^2 + ... + N^2. }
kamus
    i, total : integer
algoritma
    total <- 0
    for i <- 1 to N do
        total <- total + i * i
    endfor
    return total
end function

program DeretKuadrat
kamus
    N, hasil : integer
algoritma
    input(N)
    hasil <- jumlahKuadrat(N)
    output(hasil)
end program