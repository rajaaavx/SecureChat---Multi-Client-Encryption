package main

import (
	"bufio"
	"crypto/tls"
	"flag"
	"fmt"
	"net"
	"securechat/internal/protocol"
	"sort"
	"strings"
	"sync"
)

func main() {
	useTLS := flag.Bool("tls", true, "aktifkan enkripsi TLS")
	flag.Parseb ()

	ln, err := listen(*useTLS)

	if err != nil {
		fmt.Print("Listen Gagal Membuka server: ", err)
		return
	}

	defer ln.Close()

	fmt.Println("Server jalan di localhost:9000, nunggu client...")

	for {
		conn, err := ln.Accept()

		if err != nil {
			fmt.Println("Client Gagal Terkoneksi: ", err)
			continue
		}
		go handleClient(conn)
	}

}

var (
	clients = make(map[string]Client)
	mu      sync.Mutex
)
type Client struct{
	conn net.Conn
	room string
}

func listen(useTLS bool) (net.Listener, error) {
	addr := "localhost:9000"

	if !useTLS {
		fmt.Println("!  PERINGATAN: TLS mati, semua pesan dikirim POLOS  !")
		return net.Listen("tcp", addr)
	}

	cert, err := tls.LoadX509KeyPair("certs/cert.pem", "certs/key.pem")
	if err != nil {
		return nil, err
	}

	config := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS13,
	}
	fmt.Println("@ TLS 1.3 aktif")
	return tls.Listen("tcp", addr, config)
}

func addClient(name string, conn net.Conn) bool {
	mu.Lock()
	defer mu.Unlock()
	if _, ada := clients[name]; ada {
		return false
	}
	clients[name] = Client{conn : conn, room: "lobby"}
	return true
}

func removeClient(name string) {
	mu.Lock()
	delete(clients, name)
	mu.Unlock()
}

func broadcast(from string, mess string) {
	mu.Lock()
	defer mu.Unlock()
	room := clients[from].room
	for name, c := range clients {
		if name != from && c.room == room{ //bandingin nama dengan nama pengirim
			fmt.Fprintln(c.conn, mess)
		}
	}
}

func sendPrivate(to string, mess string) bool{
	mu.Lock()
	defer mu.Unlock()
	c, ada := clients[to]
	if !ada{
		return false
	}
	fmt.Fprintln(c.conn, mess)
	return true
}

func onlineUser() []string{
	mu.Lock()
	defer mu.Unlock()

	names := []string{}
	for name := range clients{
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func joinRoom(name string, room string) string{
	mu.Lock()
	defer mu.Unlock()
	c := clients[name]
	old := c.room
	c.room = room
	clients[name] = c
	return old 
}

func handleClient(conn net.Conn) {
	defer conn.Close()
	address := conn.RemoteAddr().String()
	fmt.Println("Client Terhubung: ", address)

	name := ""

	scan := bufio.NewScanner(conn)
	for scan.Scan(){
		cmd, arg := protocol.Parse(scan.Text())

		if name == "" && cmd != "LOGIN" && cmd != "QUIT" {
			fmt.Fprintln(conn, "Error login: LOGIN <name>")
			continue
		}

		switch cmd {
		case "LOGIN":
			if name != "" {
				fmt.Fprintln(conn, "Kamu sudah login sebagai: "+name)
				continue
			}
			if !protocol.ValidName(arg) {
				fmt.Fprintln(conn, "ERROR nama [1-16]CHAR, tanpa spasi!")
				continue
			}
			if !addClient(arg, conn) {
				fmt.Fprintln(conn, "ERROR nama "+arg+", sudah di pakai!")
				continue
			}
			name = arg
			defer removeClient(name)
			fmt.Println(address, "Login sebagai, ", name)
			fmt.Fprintln(conn, name + "joined")
			broadcast(name, name + "Joined!")
		case "MSG":
			mess := "[" + name + "] " + arg
			fmt.Println(mess)
			broadcast(name, mess)
		case "PRIVATE":
			parts := strings.SplitN(arg, " ", 2)
			if len(parts) <2 || parts[1] == ""{
				fmt.Fprintln(conn, "Error Format: PRIVATE <name> <pesan>")
				continue
			}
			
			target, text := parts[0], parts[1]
			if !sendPrivate(target, "[PRIVATE from "+name+"] "+text){
				fmt.Fprintln(conn, "Error user dengan nama "+target+" Tidak Ditemukan.")
				continue
			}
			fmt.Fprintln(conn, "[PRIVATE ke "+target+"] " + text)

		case "JOIN":
			if !protocol.ValidName(arg){
				fmt.Fprintln(conn, "Username Invalid!")
				continue
			}
			broadcast(name, "* "+ name +" Meninggalkan room")
			old := joinRoom(name, arg)
			broadcast(name, "* "+ name +" Masuk ke room")
			fmt.Fprintln(conn, "* Memindahkan dari "+ arg +" ke "+ old)
		case "LIST":
			names := onlineUser()
			fmt.Fprintln(conn, "ONLINE: "+ strings.Join(names, ", "))
		case "QUIT":
			fmt.Fprintln(conn, "Good bye!")
			if name!=""{
				broadcast(name, "* " + name + " keluar")
			}
			return
		default:
			fmt.Fprintln(conn, "Error command unidentify: ", cmd)
		}

	}

	fmt.Println("Client Terputus...")
}
