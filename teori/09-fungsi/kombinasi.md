function faktorial(n : integer) -> integer
{ Fungsi mengembalikan nilai n! }
kamus
    i, hasil : integer
algoritma
    hasil <- 1
    for i <- 1 to n do
        hasil <- hasil * i
    endfor
    return hasil
end function

function kombinasi(n, r : integer) -> integer
{ Fungsi mengembalikan nilai C(n, r) = n! / (r! x (n-r)!). }
    return faktorial(n) div (faktorial(r) * faktorial(n - r))
end function

program Kombinasi
kamus
    x, y, n, r, hasilKombinasi : integer
algoritma
    input(x, y)
    if x >= y then
        n <- x
        r <- y
    else
        n <- y
        r <- x
    endif
    hasilKombinasi <- kombinasi(n, r)
    output(faktorial(x), faktorial(y), hasilKombinasi)
end program