package main
import "fmt"
// Factory function yang menghasilkan fungsi penambah dengan nilai awal tertentu
func makeAdder(initial int) func(int) int {
    sum := initial // variabel luar yang diikat oleh closure
    // closure yang mengakses dan memodifikasi variabel sum
    return func(x int) int {
        sum += x
        return sum
    }
}
func main() {
    // Membuat fungsi penambah dengan nilai awal 10

	adder := makeAdder(10)
    fmt.Println(adder(5))  // Output: 15 (10 + 5)
    fmt.Println(adder(3))  // Output: 18 (15 + 3)
    fmt.Println(adder(7))  // Output: 25 (18 + 7)
   
    // Contoh penggunaan closure untuk membatasi akses ke variabel
    counter := func() func() int {
        count := 0 // variabel privat yang tidak bisa diakses langsung dari luar
        return func() int {
            count++
            return count
        }
    }()
    fmt.Println(counter()) 
    fmt.Println(counter()) 
    fmt.Println(counter()) 

    // Contoh sederhana callback dengan closure
    callback := func(msg string) func() {
        return func() {
            fmt.Println("Callback message:", msg)
        }
    }
    cb := callback("Hello from closure callback!")
    cb() // Output: Callback message: Hello from closure callback!
}