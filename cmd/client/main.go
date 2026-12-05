package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"net"
	"os"
)

func main() {
	useTLS := flag.Bool("tls", true, "aktifkan enkripsi TLS")
	flag.Parse()

	conn, err := dial(*useTLS)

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

func dial(useTLS bool) (net.Conn, error){
	addr := "localhost:9000"

	if !useTLS {
		fmt.Println("!  PERINGATAN: TLS mati, semua pesan dikirim POLOS  !")
		return net.Dial("tcp", addr)
	}
	certData, err := os.ReadFile("certs/cert.pem")
	if err != nil {
		return nil, err
	}
	trusted := x509.NewCertPool()
	if !trusted.AppendCertsFromPEM(certData) {
		return nil, fmt.Errorf("isi cert.pem tidak valid")
	}
	config := &tls.Config{
		RootCAs:    trusted,
		ServerName: "localhost",
		MinVersion: tls.VersionTLS13,
	}
	return tls.Dial("tcp", addr, config)

}

func getMess(conn net.Conn){
	scan := bufio.NewScanner(conn)
	for scan.Scan(){
		fmt.Println(scan.Text())
	}
	fmt.Println("Client Terputus Dari Server")
	os.Exit(0)
}