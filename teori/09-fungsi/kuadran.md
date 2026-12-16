function kuadran(x, y : integer) -> string
{ Fungsi mengembalikan letak titik (x, y) pada bidang kartesius. }
    if x = 0 and y = 0 then
        return "Titik Asal"
    else if x = 0 then
        return "Sumbu Y"
    else if y = 0 then
        return "Sumbu X"
    else if x > 0 and y > 0 then
        return "Kuadran I"
    else if x < 0 and y > 0 then
        return "Kuadran II"
    else if x < 0 and y < 0 then
        return "Kuadran III"
    else
        return "Kuadran IV"
    endif
end function

program CekKuadran
kamus
    x, y : integer
    letak : string
algoritma
    input(x, y)
    letak <- kuadran(x, y)
    output(letak)
end program