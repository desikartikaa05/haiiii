// Contoh Singkat dalam Bahasa Go

// Fungsi dalam variabel
go
funTambah := func(a int, b int) int {
    return a + b
}
fmt.Println(funTambah(2, 5)) // Output: 7

// Fungsi sebagai argumen
go
func operate(a int, b int, op func(int, int) int) int {
    return op(a, b)
}
result := operate(10, 20, add) // add adalah fungsi penjumlahan

// Fungsi sebagai hasil pengembalian
go
func multiplier(factor int) func(int) int {
    return func(x int) int {
        return x * factor
    }
}
kaliDua := multiplier(2)
fmt.Println(kaliDua(5)) // Output: 10

// Fungsi dalam struktur data
go
operators := []func(int, int) int{add, subtract, multiply}
fmt.Println(operators[0](10, 20)) // Output: hasil add
