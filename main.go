package main

import (
    "fmt"
    "net"
)

func escanearPuerto(host string, puerto int) {
    direccion := fmt.Sprintf("%s:%d", host, puerto)
    conn, err := net.Dial("tcp", direccion)
    if err != nil {
        fmt.Printf("Puerto %d: cerrado\n", puerto)
        return
    }
    conn.Close()
    fmt.Printf("Puerto %d: ABIERTO\n", puerto)
}

func main() {
    fmt.Println("=== PORT SCANNER ===")

    var host string
    fmt.Print("Host a escanear: ")
    fmt.Scan(&host)

    fmt.Println("Escaneando:", host)

    for puerto := 1; puerto <= 100; puerto++ {
        escanearPuerto(host, puerto)
    }
}
