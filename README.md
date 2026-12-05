# 🔐 Secure Chat: Chat Multi-Client Terenkripsi (Go + TLS 1.3)

Server chat multi-client yang ditulis dari nol pakai **Go standard library**. Satu server menghubungkan banyak client, dan semua lalu lintasnya dienkripsi **TLS 1.3**. Akun dilindungi **bcrypt**, **pembatasan percobaan login**, dan **anti-spam**.

Project ini dibuat sebagai bahan belajar cyber security. Tujuannya memahami **cara kerja enkripsi di aplikasi chat**, lalu **membuktikannya lewat penyadapan dengan Wireshark**: sebelum dan sesudah enkripsi dipasang.

---

## ✨ Fitur

| Fitur | Keterangan |
|---|---|
| Multi-client | Tiap client dilayani satu *goroutine*. Data bersama dilindungi `sync.Mutex` |
| Protokol teks | Format satu baris per pesan, mirip IRC (`PERINTAH argumen\n`) |
| Akun | `REGISTER` dan `LOGIN` pakai password. Password disimpan sebagai **hash bcrypt** |
| Room | Semua user mulai di `lobby`, bisa pindah pakai `JOIN` |
| Private message | `PRIVATE` ke satu user, bisa lintas room |
| Daftar online | `LIST`, urut abjad |
| TLS 1.3 | Hanya menerima TLS 1.3. Client memverifikasi sertifikat server |
| Anti brute force | IP diblokir 1 menit setelah 3 kali gagal login |
| Anti spam | *Token bucket*: maksimal 5 pesan beruntun, lalu 1 pesan/detik |

---

## 🏗️ Arsitektur

```
 ┌──────────┐   TLS 1.3   ┌─────────────────────────────────────────┐
 │ Client A │◄───────────►│                 SERVER                  │
 └──────────┘             │                                         │
 ┌──────────┐   TLS 1.3   │  Accept loop ──► goroutine per client   │
 │ Client B │◄───────────►│                    │                    │
 └──────────┘             │   satpam login ─► rate limit ─► switch  │
 ┌──────────┐   TLS 1.3   │                    │                    │
 │ Client C │◄───────────►│  clients map (nama → {conn, room})      │
 └──────────┘             │  auth.Store (bcrypt, data/users.json)   │
                          │  LoginGuard (per IP) · MsgLimiter       │
                          └─────────────────────────────────────────┘
```

```
.
├── cmd/
│   ├── server/main.go          # server: TLS listener, routing perintah, room, broadcast
│   └── client/main.go          # client terminal: dial TLS + verifikasi sertifikat
├── internal/
│   ├── protocol/protocol.go    # Parse() perintah + ValidName()
│   ├── auth/auth.go            # Store: Register/Check, bcrypt, simpan ke JSON
│   └── ratelimit/ratelimit.go  # LoginGuard (anti brute force) + MsgLimiter (anti spam)
├── certs/                      # cert.pem + key.pem (di-.gitignore, tidak di-commit)
├── data/                       # users.json (di-.gitignore)
└── docs/wireshark/             # bukti penyadapan: screenshot + file .pcapng
```

---

## 📜 Protokol

Satu perintah per baris, diakhiri `\n`. Kata pertama tidak peka huruf besar/kecil.

| Perintah | Butuh login? | Fungsi |
|---|---|---|
| `REGISTER <nama> <password>` | ❌ | Buat akun (nama 1–16 karakter tanpa spasi, password 8–72 karakter) |
| `LOGIN <nama> <password>` | ❌ | Masuk |
| `MSG <pesan>` | ✅ | Kirim ke semua orang di room yang sama |
| `PRIVATE <nama> <pesan>` | ✅ | Pesan pribadi ke satu user |
| `JOIN <room>` | ✅ | Pindah room |
| `LIST` | ✅ | Daftar user online |
| `QUIT` | ❌ | Keluar |

Perintah yang tidak dikenal ditolak (*allowlist*).

---

## 🛡️ Lapisan Keamanan

| Ancaman | Mitigasi | Lokasi |
|---|---|---|
| **Penyadapan** (sniffing) di jaringan | TLS 1.3 (`MinVersion: tls.VersionTLS13`) | `listen()` di server, `dial()` di client |
| **Man-in-the-Middle** (server palsu) | Client hanya percaya `certs/cert.pem` dan wajib `ServerName: "localhost"`. Tanpa `InsecureSkipVerify` | `dial()` di client |
| **Kebocoran file data akun** | Password disimpan sebagai hash **bcrypt** (one-way, ber-*salt*, sengaja lambat) | `auth.Register()` |
| **Penyamaran identitas** | `LOGIN` wajib password (`bcrypt.CompareHashAndPassword`) | `auth.Check()` |
| **User enumeration** | Pesan gagal login selalu sama: *"username atau password salah"* | `case "LOGIN"` |
| **Brute force password** | Blokir per **IP** (tanpa port, agar tidak bisa di-*bypass* dengan reconnect) setelah 3 kali gagal, selama 1 menit. Password benar pun ditolak saat diblokir | `ratelimit.LoginGuard` |
| **Spam / flooding** | Token bucket per koneksi, dicek sebelum semua perintah pasca-login | `ratelimit.MsgLimiter` |
| **Race condition / TOCTOU** | Cek-dan-simpan nama dilakukan dalam satu `Lock` | `addClient()` |
| **Input berbahaya / DoS** | Validasi panjang nama, cek `len(parts)` sebelum akses index, allowlist perintah | `protocol`, `handleClient` |
| **Kebocoran private key** | `certs/*.pem` dan `data/users.json` masuk `.gitignore` | `.gitignore` |
| **Kebocoran lewat log** | Log server hanya mencatat nama & alamat, tidak pernah password | `handleClient` |
| **Konfigurasi tidak aman** | *Secure by default*: TLS menyala kecuali sengaja dimatikan (`-tls=false`) | flag `-tls` |

---

## 🚀 Cara Menjalankan

Butuh Go 1.26+. Semua perintah dijalankan dari **folder utama** project.

```bash
# 1. Buat sertifikat self-signed (sekali saja)
cd certs
go run "C:\Program Files\Go\src\crypto\tls\generate_cert.go" --host localhost
cd ..

# 2. Jalankan server
go run ./cmd/server              # TLS 1.3 (default)
go run ./cmd/server -tls=false   # TANPA enkripsi, hanya untuk demo perbandingan

# 3. Jalankan client (satu terminal per client)
go run ./cmd/client              # atau -tls=false, harus sama dengan server
```

Contoh sesi:
```
REGISTER andre demopass123
LOGIN andre demopass123
MSG halo semua
JOIN rahasia
PRIVATE budi ketemuan jam 7
LIST
QUIT
```

---

## 🕵️ Pengujian: Penyadapan dengan Wireshark

**Setup:** Wireshark + Npcap (*Adapter for loopback traffic capture*). Skenario yang **sama persis** dijalankan dua kali, sekali tanpa TLS dan sekali dengan TLS:

```
REGISTER budi demopass123     REGISTER andre demopass123
LOGIN budi demopass123        LOGIN andre demopass123
MSG a
MSG ini pesan yang panjang banget banget banget banget
PRIVATE budi PIN ATM gua 4821
```

> Semua akun & password di pengujian ini adalah **data contoh**. File capture-nya ada di
> [`docs/wireshark/capture-A-tanpa-tls.pcapng`](docs/wireshark/capture-A-tanpa-tls.pcapng) dan
> [`docs/wireshark/capture-B-dengan-tls.pcapng`](docs/wireshark/capture-B-dengan-tls.pcapng),
> dan bisa dibuka sendiri di Wireshark. (Capture ini direkam pada port 9100, salinan uji dari server yang sama, supaya tidak bentrok dengan server yang sedang berjalan di port 9000.)

### 🔓 Ronde A: Tanpa enkripsi (`-tls=false`)

Semua yang diketik user **terbaca utuh** oleh penyadap, termasuk password dan pesan "private":

```
client → server  len=26   REGISTER budi demopass123
client → server  len=24   LOGIN andre demopass123          ← password dicuri
client → server  len=6    MSG a
client → server  len=55   MSG ini pesan yang panjang banget banget banget banget
client → server  len=30   PRIVATE budi PIN ATM gua 4821    ← pesan "pribadi" terbaca
server → budi    len=38   [PRIVATE from andre] PIN ATM gua 4821
```

![Percakapan TCP tanpa enkripsi](docs/wireshark/Full%20Tcp%20Conversation.png)

### 🔒 Ronde B: Dengan TLS 1.3

Wireshark hanya melihat **handshake** dan rekaman `Application Data` yang terenkripsi:

```
53194 → 9100   TLSv1.3   Client Hello (SNI=localhost)
9100 → 53194   TLSv1.3   Server Hello, Change Cipher Spec, Application Data, ...
53198 → 9100   TLSv1.3   Application Data   (len=28)
53198 → 9100   TLSv1.3   Application Data   (len=77)
53198 → 9100   TLSv1.3   Application Data   (len=52)
```

Pencarian kata kunci di **byte mentah** seluruh paket:

| Kata dicari | Ronde A (tanpa TLS) | Ronde B (TLS 1.3) |
|---|---|---|
| `demopass123` | **4 paket** 😱 | **0 paket** ✅ |
| `PIN ATM` | **3 paket** 😱 | **0 paket** ✅ |
| `LOGIN` | **2 paket** 😱 | **0 paket** ✅ |

### 🧐 Ronde C: Yang *masih* bocor walaupun sudah TLS (metadata)

TLS menyembunyikan **isi**, tapi bukan **keberadaan** komunikasi. Dari capture Ronde B, penyadap masih bisa melihat:

1. **Siapa ↔ siapa**: IP dan port tiap koneksi.
2. **Kapan**: timestamp tiap paket.
3. **Nama server tujuan**: SNI `localhost` terlihat polos di *Client Hello*.
4. **Panjang tiap pesan**: TLS 1.3 menambah *overhead* tetap **22 byte** per pesan, jadi panjang asli bisa dihitung:

| Pesan asli | Panjang tanpa TLS | Panjang dengan TLS | Selisih |
|---|---|---|---|
| `MSG a` | 6 | 28 | +22 |
| `MSG ini pesan yang panjang ...` | 55 | 77 | +22 |
| `PRIVATE budi PIN ATM gua 4821` | 30 | 52 | +22 |

Penyadap tidak tahu **isi** pesannya, tapi tahu persis **berapa karakter** yang diketik.

### Kesimpulan

| | Tanpa TLS | Dengan TLS 1.3 |
|---|---|---|
| Isi pesan & password | 😱 terbaca | 🔒 tersembunyi |
| IP, port, waktu | terlihat | **tetap terlihat** |
| Panjang pesan | terlihat | **tetap bisa dihitung** |
| Nama server (SNI) | terlihat | **tetap terlihat** |

---

## ⚠️ Keterbatasan & Pengembangan Berikutnya

Project ini dibuat untuk belajar, jadi ada keterbatasan yang **disadari**:

- **Bukan end-to-end encryption.** TLS hanya melindungi jalur client ↔ server. **Server tetap bisa membaca semua pesan**, termasuk `PRIVATE`. Pengembangan berikutnya: enkripsi E2E (misalnya pertukaran kunci X25519 antar client, server hanya meneruskan *ciphertext*).
- **Metadata bocor** (lihat Ronde C). Bisa dikurangi dengan *padding* pesan ke ukuran tetap.
- **Sertifikat self-signed**: client harus memegang `cert.pem` secara manual. Di produksi, pakai sertifikat dari Certificate Authority.
- **`REGISTER` belum dibatasi**: attacker bisa membuat banyak akun dan membebani CPU (bcrypt) & disk. Perlu rate limit juga.
- **Blokir per IP** bisa ikut memblokir banyak orang di balik satu NAT (misalnya jaringan kampus), dan datanya hilang saat server restart.
- **Timing attack**: login dengan username yang tidak ada lebih cepat dibalas (bcrypt tidak dijalankan), sehingga keberadaan username bisa ditebak dari waktu respons. Solusi: tetap jalankan bcrypt terhadap hash *dummy*.
- **Broadcast memegang lock saat menulis ke jaringan**: satu client yang lambat bisa menahan client lain. Solusi: antrean (*channel*) per client.

---

## 📚 Yang Dipelajari

- Dasar jaringan: TCP, port, *3-way handshake* (terlihat langsung di Wireshark), *keep-alive*
- Concurrency Go: goroutine, `sync.Mutex`, *race condition* & TOCTOU
- Desain protokol & validasi input (*allowlist*, cek batas index, batas panjang)
- TLS 1.3: sertifikat vs private key, handshake, verifikasi identitas server, bahaya `InsecureSkipVerify`
- Hash password vs enkripsi, *salt*, kenapa bcrypt sengaja lambat, batas 72 byte bcrypt
- Rate limiting: blokir per IP vs per user vs per koneksi, algoritma *token bucket*
- Kebocoran tak terduga: password bisa bocor lewat **log** (mis. `fmt.Println(conn)` membuang isi buffer koneksi)
- Analisis traffic: filter Wireshark, *Follow TCP Stream*, *Decode As*, membaca SNI

---

## ⚖️ Etika

Semua penyadapan dilakukan **hanya pada traffic milik sendiri** di `localhost`. Menyadap jaringan orang lain tanpa izin melanggar hukum (UU ITE).
