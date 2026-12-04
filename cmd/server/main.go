package main

import (
	"bufio"
	"fmt"
	"net"
	"sync"
	"securechat/internal/protocol"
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

var (
	clients = make(map[net.Conn]bool)
	mu 		sync.Mutex
)

func addClient(conn net.Conn){
	mu.Lock()
	clients[conn] = true
	mu.Unlock()
}

func removeClient(conn net.Conn){
	mu.Lock()
	delete(clients, conn)
	mu.Unlock()
}

func broadcast(from net.Conn, mess string){
	mu.Lock()
	defer mu.Unlock()
	for c:=range clients{
		if c != from {
			fmt.Fprintln(c, mess)
		}
	}
}

func handleClient(conn net.Conn){
	defer conn.Close()
	address := conn.RemoteAddr().String()

	addClient(conn)
	defer removeClient(conn)
	fmt.Println("Client Terhubung: ", address)

	scan := bufio.NewScanner(conn)
	for scan.Scan(){
		cmd, arg := protocol.Parse(scan.Text())

		switch cmd{
		case "MSG":
			mess := "[" + address + "] " + arg
			fmt.Println(mess)
			broadcast(conn, mess)
		case "QUIT":
			fmt.Fprintln(conn, "Good bye!")
			return
		default : 
			fmt.Fprintln(conn, "Error command unidentify: ", cmd)
		}
		
	}

	fmt.Println("Client Terputus...")
}