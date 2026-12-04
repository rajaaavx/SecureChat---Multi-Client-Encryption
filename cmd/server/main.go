package main

import (
	"bufio"
	"fmt"
	"net"
)

func main() {
	ln, err := net.Listen("tcp", "localhost:9000")

	if err != nil{
		fmt.Print("Listen Gagal Membuka server: ", err)
		return
	}

	defer ln.Close()
	
	fmt.Println("Server jalan di localhost:9000, nunggu client...")

	conn,err := ln.Accept()

	if err != nil{
		fmt.Println("Client Gagal Terkoneksi: ", err)
		return
	}
	defer conn.Close()
	fmt.Println("Client terhubung dari: ", conn.RemoteAddr().Network())

	scan := bufio.NewScanner(conn)

	for scan.Scan(){
		mess := scan.Text()
		fmt.Println("Pesan Masuk: ", mess)
	}

	fmt.Println("Client Terputus.")
	
}