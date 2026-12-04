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
	
	for {
		conn,err := ln.Accept()
		
		if err != nil{
			fmt.Println("Client Gagal Terkoneksi: ", err)
			continue
		}
		go handleClient(conn)
	}
	
}

func handleClient(conn net.Conn){
	defer conn.Close()
	address := conn.RemoteAddr().String()
	fmt.Println("Client Terhubung: ", address)

	scan := bufio.NewScanner(conn)
	for scan.Scan(){
		fmt.Println("[" + address + "]", scan.Text())
	}

	fmt.Println("Client Terputus...")
}