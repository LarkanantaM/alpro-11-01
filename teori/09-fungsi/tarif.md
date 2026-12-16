function tarifParkir(jam : integer) -> integer
{ Fungsi mengembalikan total tarif parkir berdasarkan lama parkir. }
    if jam <= 2 then
        return 5000
    else
        return 5000 + (jam - 2) * 3000
    endif
end function

program HitungParkir
kamus
    jam, total : integer
algoritma
    input(jam)
    total <- tarifParkir(jam)
    output(total)
end program