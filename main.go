package main

import (
    "fmt"
    "net"
    "sync"
)

func escanearPuerto(host string, puerto int, wg *sync.WaitGroup) {
    defer wg.Done()
    direccion := fmt.Sprintf("%s:%d", host, puerto)
    conn, err := net.Dial("tcp", direccion)
    if err != nil {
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

    var wg sync.WaitGroup

    for puerto := 1; puerto <= 1024; puerto++ {
        wg.Add(1)
        go escanearPuerto(host, puerto, &wg)
    }

    wg.Wait()
    fmt.Println("Escaneo completado.")
}
