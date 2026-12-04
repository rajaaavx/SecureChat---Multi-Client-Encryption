package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:9000")

	if err != nil{
		fmt.Println("Gagal Menghubungkan ke server: ",  err)
		return
	}

	defer conn.Close()
	fmt.Println("Berhasil terhubung ke Server! Ctrl + C untuk keluar.")

	go getMess(conn)
	keyboard := bufio.NewScanner(os.Stdin)

	for keyboard.Scan(){
		mess := keyboard.Text()

		_, err = fmt.Fprintln(conn, mess)
		if err != nil{
			fmt.Println("Gagal Mengirimkan Pesan ke Server: ", err)
			return
		}
	}
}

func getMess(conn net.Conn){
	scan := bufio.NewScanner(conn)
	for scan.Scan(){
		fmt.Println(scan.Text())
	}
	fmt.Println("Client Terputus Dari Server")
	os.Exit(0)
}