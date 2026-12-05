# 🔐 Secure Chat: Encrypted Multi-Client Chat (Go + TLS 1.3)

A multi-client chat server written from scratch in **Go**. One server connects many clients, and all traffic is encrypted with **TLS 1.3**. Accounts are protected with **bcrypt**, **login attempt limiting**, and **anti-spam rate limiting**.

This is a cyber security learning project. The goal was to understand **how encryption works in a chat application**, then **prove it by sniffing the traffic with Wireshark**, before and after encryption was added.

---

## 📊 Results at a Glance

| Metric | Result |
|---|---|
| Functional + security test cases | **44 / 44 passed (100%)** |
| Concurrent sessions (TLS + login) | **2,000 clients, 100% success** |
| Memory per client | **~40 KB** (88 MB total for 2,000 clients) |
| Broadcast throughput | **~47,850 messages delivered/second** (49,500 deliveries in 1.03 s, 0 lost) |
| Message latency | **p50 0.71 ms · p95 1.70 ms · p99 2.24 ms** (50-user room) |
| TLS 1.3 handshake | **4.85 ms average · 6.54 ms p99** (300 connections) |
| Fuzzing | **3,020 random/malformed inputs, 0 crashes** |
| Brute force | **50 guesses → 47 blocked (94%)**, capped at **4,320 guesses/day** (vs. unlimited) |
| Spam | **100 back-to-back messages → 95 blocked (95%)** |
| Password leakage | **0** in the account file (1,121 accounts), **0** in 3,941 log lines, **0** in TLS traffic |
| bcrypt salting | **1,121 accounts with the same password → 1,121 distinct hashes (100% unique)** |

How each number was measured is explained in [Testing Methodology](#-testing-methodology).

---

## ✨ Features

| Feature | Details |
|---|---|
| Multi-client | One *goroutine* per client. Shared state is guarded by `sync.Mutex` |
| Text protocol | One command per line, IRC-style (`COMMAND args\n`) |
| Accounts | `REGISTER` and `LOGIN` with a password, stored as a **bcrypt hash** |
| Rooms | Everyone starts in `lobby` and can switch with `JOIN` |
| Private messages | `PRIVATE` to a single user, works across rooms |
| Online list | `LIST`, sorted alphabetically |
| TLS 1.3 | TLS 1.3 only. The client verifies the server certificate |
| Brute-force protection | IP blocked for 1 minute after 3 failed logins |
| Anti-spam | *Token bucket*: burst of 5 messages, then 1 message/second |

---

## 🏗️ Architecture

```
 ┌──────────┐   TLS 1.3   ┌─────────────────────────────────────────┐
 │ Client A │◄───────────►│                 SERVER                  │
 └──────────┘             │                                         │
 ┌──────────┐   TLS 1.3   │  Accept loop ──► goroutine per client   │
 │ Client B │◄───────────►│                    │                    │
 └──────────┘             │   login guard ─► rate limit ─► switch   │
 ┌──────────┐   TLS 1.3   │                    │                    │
 │ Client C │◄───────────►│  clients map (name → {conn, room})      │
 └──────────┘             │  auth.Store (bcrypt, data/users.json)   │
                          │  LoginGuard (per IP) · MsgLimiter       │
                          └─────────────────────────────────────────┘
```

```
.
├── cmd/
│   ├── server/main.go          # server: TLS listener, command routing, rooms, broadcast
│   └── client/main.go          # terminal client: TLS dial + certificate verification
├── internal/
│   ├── protocol/protocol.go    # Parse() commands + ValidName()
│   ├── auth/auth.go            # Store: Register/Check, bcrypt, JSON persistence
│   └── ratelimit/ratelimit.go  # LoginGuard (anti brute force) + MsgLimiter (anti spam)
├── certs/                      # cert.pem + key.pem (git-ignored, never committed)
├── data/                       # users.json (git-ignored)
└── docs/wireshark/             # sniffing evidence: screenshots + .pcapng captures
```

---

## 📜 Protocol

One command per line, terminated by `\n`. The command word is case-insensitive.

| Command | Login required? | Purpose |
|---|---|---|
| `REGISTER <name> <password>` | ❌ | Create an account (name 1–16 chars, no spaces; password 8–72 chars) |
| `LOGIN <name> <password>` | ❌ | Sign in |
| `MSG <text>` | ✅ | Send to everyone in the same room |
| `PRIVATE <name> <text>` | ✅ | Private message to one user |
| `JOIN <room>` | ✅ | Switch rooms |
| `LIST` | ✅ | List online users |
| `QUIT` | ❌ | Disconnect |

Unknown commands are rejected (*allowlist*).

---

## 🛡️ Security Controls

| Threat | Mitigation | Where |
|---|---|---|
| **Eavesdropping** on the network | TLS 1.3 only (`MinVersion: tls.VersionTLS13`) | `listen()` in server, `dial()` in client |
| **Man-in-the-Middle** (fake server) | Client trusts only `certs/cert.pem` and requires `ServerName: "localhost"`. No `InsecureSkipVerify` | `dial()` in client |
| **Account file leak** | Passwords stored as **bcrypt** hashes (one-way, salted, deliberately slow) | `auth.Register()` |
| **Impersonation** | `LOGIN` requires a password (`bcrypt.CompareHashAndPassword`) | `auth.Check()` |
| **User enumeration** | Same error for wrong user and wrong password: *"username atau password salah"* | `case "LOGIN"` |
| **Password brute force** | Blocked per **IP** (port stripped, so reconnecting doesn't bypass it) after 3 failures for 1 minute. Even the correct password is rejected while blocked | `ratelimit.LoginGuard` |
| **Spam / flooding** | Per-connection token bucket, checked before every post-login command | `ratelimit.MsgLimiter` |
| **Race condition / TOCTOU** | Name check-and-insert done under a single `Lock` | `addClient()` |
| **Malicious input / DoS** | Name length validation, `len(parts)` checked before indexing, command allowlist | `protocol`, `handleClient` |
| **Private key leak** | `certs/*.pem` and `data/users.json` are in `.gitignore` | `.gitignore` |
| **Leaks through logs** | Server logs only names and addresses, never passwords | `handleClient` |
| **Insecure configuration** | *Secure by default*: TLS is on unless explicitly disabled (`-tls=false`) | `-tls` flag |

---

## 🚀 Running It

Requires Go 1.26+. Run every command from the **project root**.

```bash
# 1. Generate a self-signed certificate (once)
cd certs
go run "C:\Program Files\Go\src\crypto\tls\generate_cert.go" --host localhost
cd ..

# 2. Start the server
go run ./cmd/server              # TLS 1.3 (default)
go run ./cmd/server -tls=false   # NO encryption, for the comparison demo only

# 3. Start clients (one terminal each)
go run ./cmd/client              # or -tls=false, must match the server
```

Example session:
```
REGISTER andre demopass123
LOGIN andre demopass123
MSG hello everyone
JOIN secret
PRIVATE budi see you at 7
LIST
QUIT
```

---

## 🧪 Testing Methodology

All tests are **end-to-end**. They run against the real server binary over real TLS 1.3 connections, not unit tests with mocks.

### Test environment

| | |
|---|---|
| CPU | AMD Ryzen 7 7435HS (16 threads) |
| RAM | 16 GB |
| OS | Windows 11 |
| Go | 1.26.0 |
| Network | loopback (`localhost`), TLS 1.3 on for every test |
| Test data | Dummy accounts and passwords only |

### Test harness

- The server is built from this repository and started as a **separate process**. Its stdout is saved to a log file so the log can be inspected afterwards.
- A Go load-testing program opens many **real TLS 1.3 client connections**. It uses the same certificate verification as `cmd/client` (trusted `cert.pem`, `ServerName: localhost`, TLS 1.3 minimum).
- Each simulated client has a background reader goroutine that keeps consuming server messages, just like the real client.
- Test accounts are **pre-generated with bcrypt cost 10** (the same cost the server uses) and written to `data/users.json` before the server starts, so load tests don't wait on thousands of sequential registrations.
- Latency figures (p50/p95/p99) are percentiles over all collected samples.
- Server memory is the **working set of the server process** as reported by Windows `tasklist`.

### How each number was obtained

| Metric | Method |
|---|---|
| **TLS handshake time** | 300 sequential `tls.Dial` calls, timing each full handshake (TCP connect + TLS 1.3 handshake + certificate verification). The negotiated version and cipher suite were read from the connection state: `TLS 1.3`, `TLS_AES_128_GCM_SHA256` |
| **bcrypt cost** | 20 `REGISTER` and 20 `LOGIN` commands, timed from sending the command to receiving the server's reply. Result: ~97 ms register, ~96 ms login |
| **Concurrent sessions** | 2,000 clients connect in waves of 100. Each one completes TLS + `LOGIN` and then **stays connected**. Successful sessions and server memory were recorded at 500 / 1,000 / 1,500 / 2,000. Memory per client = (memory now − idle memory) ÷ sessions |
| **Message latency** | 50 logged-in clients join the same room. 25 of them each send one `MSG` containing its send timestamp in nanoseconds. Every receiver computes *receive time − send time*. Both sides share the same machine clock. 25 × 49 = **1,225 samples**, all received |
| **Broadcast throughput** | 100 clients join one room and each sends 5 messages at the same moment (within the rate limiter's burst of 5). Every message must reach the other 99 users: 100 × 5 × 99 = **49,500 deliveries**. Throughput = deliveries ÷ time until the last one arrives |
| **Functional tests (31)** | Scripted client sessions that send a command and check that the expected reply arrives, or that a message must **not** arrive (no echo to sender, no cross-room or private-message leaks). Includes a server restart to verify accounts persist |
| **Fuzzing** | 20 connections (10 not logged in, 10 logged in) send **3,020 inputs**: random bytes, empty lines, lines up to 5,000 chars, one 100 KB line per connection, Unicode, format strings (`%s%n%x`), null bytes, and commands with missing arguments. Random generator seeded (42) for reproducibility. **Pass = the server process is still running and a fresh client can still log in** |
| **Spam** | A logged-in client sends 100 `MSG` lines back to back. An observer in the same room counts what actually arrives in 3 s, and the sender counts *"terlalu cepat"* rejections: **5 delivered, 95 blocked** |
| **Brute force** | One connection sends 50 `LOGIN` attempts with wrong passwords. Replies are counted: 3 processed, then 47 *"terlalu banyak percobaan"*. Then the **correct** password is sent (must still be rejected), then a **new connection** with a new port tries again (must still be blocked). Daily cap = 3 attempts × 1,440 minutes = **4,320** |
| **Password storage** | `data/users.json` (1,121 accounts, all with the same password) is scanned for the plaintext password (**0 hits**), hashes are checked to be bcrypt cost 10 (`$2a$10$`, 60 chars), and unique hashes are counted (**1,121 / 1,121**) |
| **Log leakage** | The full server log from all tests (**3,941 lines**) is searched for every test password, including the wrong ones used in failed logins: **0 hits** |
| **TLS negative tests** | Connections the server or client must refuse: a plaintext TCP client, a client capped at TLS 1.2, a client that doesn't trust the certificate, and a client expecting a different server name |
| **Sniffing** | Traffic captured on the Npcap loopback adapter with `tshark` while running the **same script** twice (`-tls=false`, then TLS). Raw packet bytes searched with the display filter `frame contains "<word>"` |
| **TLS overhead** | Same message, compared `tcp.len` between the two captures: always **+22 bytes** (5-byte record header + 1-byte content type + 16-byte AES-GCM authentication tag) |

---

## 📈 Detailed Results

### Performance

**TLS 1.3 handshake (300 sequential connections)**

| Version | Cipher suite | Average | p50 | p95 | p99 |
|---|---|---|---|---|---|
| TLS 1.3 | `TLS_AES_128_GCM_SHA256` | 4.85 ms | 4.83 ms | 6.04 ms | 6.54 ms |

**bcrypt cost (cost 10)**

| Operation | n | Average | p95 |
|---|---|---|---|
| `REGISTER` (hash) | 20 | 96.8 ms | 100.9 ms |
| `LOGIN` (verify) | 20 | 95.9 ms | 104.8 ms |

~100 ms per attempt is **intentional**: users don't notice it, but it slows down offline password cracking.

**Concurrent sessions (waves of 100, all kept open)**

| Active sessions | Success | Server memory | Per client |
|---|---|---|---|
| 500 | 500 (100%) | 34.5 MB | 47.0 KB |
| 1,000 | 1,000 (100%) | 53.0 MB | 42.0 KB |
| 1,500 | 1,500 (100%) | 71.5 MB | 40.4 KB |
| **2,000** | **2,000 (100%)** | **88.1 MB** | **38.5 KB** |

**Message latency (50-user room, 1,225 deliveries)**

| Average | p50 | p95 | p99 | Max |
|---|---|---|---|---|
| 0.83 ms | 0.71 ms | 1.70 ms | 2.24 ms | 2.24 ms |

**Broadcast throughput (100-user room, 5 messages each at once)**

| Messages in | Deliveries | Time | Throughput |
|---|---|---|---|
| 500 | **49,500 / 49,500 (100%)** | 1.034 s | **~47,850 deliveries/s** |

### Functional tests: 31 / 31 passed

| Category | Test | Result |
|---|---|---|
| Auth | REGISTER valid account | ✅ |
| Auth | REGISTER duplicate username rejected | ✅ |
| Auth | REGISTER password < 8 chars rejected | ✅ |
| Auth | REGISTER password > 72 chars rejected | ✅ |
| Auth | REGISTER username > 16 chars rejected | ✅ |
| Auth | REGISTER without password → format error | ✅ |
| Auth | LOGIN without password → format error (no crash) | ✅ |
| Auth | LOGIN wrong password rejected | ✅ |
| Auth | LOGIN unknown user → identical error (anti user enumeration) | ✅ |
| Auth | LOGIN correct password succeeds | ✅ |
| Auth | Account already online cannot log in twice | ✅ |
| Access | Commands before login rejected | ✅ |
| Access | LIST before login rejected | ✅ |
| Chat | MSG received by other users in the same room | ✅ |
| Chat | MSG not echoed back to sender | ✅ |
| Chat | PRIVATE received by target | ✅ |
| Chat | PRIVATE not leaked to other users | ✅ |
| Chat | PRIVATE confirmation sent to sender | ✅ |
| Chat | PRIVATE to unknown user → error | ✅ |
| Chat | PRIVATE without text → format error (no crash) | ✅ |
| Chat | LIST shows online users | ✅ |
| Protocol | Unknown command rejected (allowlist) | ✅ |
| Protocol | Commands are case-insensitive | ✅ |
| Room | JOIN switches room | ✅ |
| Room | Old room members are notified | ✅ |
| Room | Room messages don't leak to other rooms | ✅ |
| Room | Invalid room name rejected | ✅ |
| Session | QUIT gets a reply | ✅ |
| Session | Connection actually closed after QUIT | ✅ |
| Session | Other users notified on QUIT | ✅ |
| Persistence | Accounts survive a server restart | ✅ |

### Security tests: 13 / 13 passed

| Category | Test | Result |
|---|---|---|
| TLS | Plaintext client rejected by server | ✅ |
| TLS | TLS 1.2 client rejected (TLS 1.3 only) | ✅ |
| TLS | Untrusted certificate rejected by client (anti-MITM) | ✅ |
| TLS | Mismatched server name rejected (anti-MITM) | ✅ |
| Robustness | **3,020 random/malformed inputs** over 20 connections: **0 crashes**, server still accepts new logins | ✅ |
| Rate limit | **100 back-to-back messages → 5 delivered, 95 blocked** | ✅ |
| Storage | 1,121 accounts in `users.json`, **0 plaintext passwords** | ✅ |
| Storage | **1,121 accounts with the same password → 1,121 different hashes** (unique salts) | ✅ |
| Storage | Every hash is bcrypt cost 10 | ✅ |
| Logging | **3,941 server log lines, 0 leaked passwords** | ✅ |
| Brute force | **50 guesses → 3 processed, 47 blocked** | ✅ |
| Brute force | Correct password still rejected while blocked | ✅ |
| Brute force | Reconnecting (new port) is still blocked | ✅ |

---

## 🕵️ Sniffing Test: Wireshark

**Setup:** Wireshark + Npcap (*Adapter for loopback traffic capture*). The **exact same scenario** was run twice, once without TLS and once with TLS:

```
REGISTER budi demopass123     REGISTER andre demopass123
LOGIN budi demopass123        LOGIN andre demopass123
MSG a
MSG ini pesan yang panjang banget banget banget banget
PRIVATE budi PIN ATM gua 4821
```

> All accounts and passwords here are **dummy data**. The capture files are
> [`docs/wireshark/capture-A-tanpa-tls.pcapng`](docs/wireshark/capture-A-tanpa-tls.pcapng) and
> [`docs/wireshark/capture-B-dengan-tls.pcapng`](docs/wireshark/capture-B-dengan-tls.pcapng),
> and can be opened in Wireshark. (They were recorded on port 9100, a test copy of the same server, so they wouldn't clash with the server already running on port 9000.)

### 🔓 Round A: No encryption (`-tls=false`)

Everything the user types is **fully readable** by an eavesdropper, including passwords and "private" messages:

```
client → server  len=26   REGISTER budi demopass123
client → server  len=24   LOGIN andre demopass123          ← password stolen
client → server  len=6    MSG a
client → server  len=55   MSG ini pesan yang panjang banget banget banget banget
client → server  len=30   PRIVATE budi PIN ATM gua 4821    ← "private" message readable
server → budi    len=38   [PRIVATE from andre] PIN ATM gua 4821
```

![TCP conversation without encryption](docs/wireshark/Full%20Tcp%20Conversation.png)

### 🔒 Round B: TLS 1.3

Wireshark only sees the **handshake** and encrypted `Application Data` records:

```
53194 → 9100   TLSv1.3   Client Hello (SNI=localhost)
9100 → 53194   TLSv1.3   Server Hello, Change Cipher Spec, Application Data, ...
53198 → 9100   TLSv1.3   Application Data   (len=28)
53198 → 9100   TLSv1.3   Application Data   (len=77)
53198 → 9100   TLSv1.3   Application Data   (len=52)
```

Keyword search across the **raw bytes** of every packet:

| Search term | Round A (no TLS) | Round B (TLS 1.3) |
|---|---|---|
| `demopass123` | **4 packets** 😱 | **0 packets** ✅ |
| `PIN ATM` | **3 packets** 😱 | **0 packets** ✅ |
| `LOGIN` | **2 packets** 😱 | **0 packets** ✅ |

### 🧐 Round C: What *still* leaks with TLS (metadata)

TLS hides the **content**, not the **existence** of the conversation. From the Round B capture, an eavesdropper can still see:

1. **Who talks to whom**: IP and port of every connection.
2. **When**: the timestamp of every packet.
3. **Which server**: the SNI `localhost` is visible in plain text in the *Client Hello*.
4. **How long each message is**: TLS 1.3 adds a constant **22 bytes** per message, so the original length can be calculated:

| Original message | Length without TLS | Length with TLS | Difference |
|---|---|---|---|
| `MSG a` | 6 | 28 | +22 |
| `MSG ini pesan yang panjang ...` | 55 | 77 | +22 |
| `PRIVATE budi PIN ATM gua 4821` | 30 | 52 | +22 |

The eavesdropper doesn't know **what** was typed, but knows exactly **how many characters**.

| | Without TLS | With TLS 1.3 |
|---|---|---|
| Message content & passwords | 😱 readable | 🔒 hidden |
| IP, port, timing | visible | **still visible** |
| Message length | visible | **still computable** |
| Server name (SNI) | visible | **still visible** |

---

## ⚠️ Known Limitations & Next Steps

This is a learning project, and these limitations are **known**:

- **Not end-to-end encrypted.** TLS only protects the client ↔ server hop. **The server can still read every message**, including `PRIVATE`. Next step: E2E encryption (e.g. X25519 key exchange between clients, so the server only relays ciphertext).
- **Metadata leaks** (see Round C). Could be reduced by padding messages to fixed sizes.
- **Self-signed certificate**: the client must hold `cert.pem` manually. In production, use a certificate from a Certificate Authority.
- **Connection bursts (measured):** when hundreds of clients connect in the exact same instant, only ~200–280 get through. The rest are refused by the Windows listen backlog before reaching the server code. Gradual connections are not affected (2,000/2,000).
- **Logins slow down as the server fills up (measured):** going from 1,500 to 2,000 sessions, each wave of logins took longer, because every login is broadcast to everyone in `lobby` while holding the lock (O(n) work per login). The same lock is held while writing to the network, so one slow client can stall others. Fix: a per-client send queue (*channel*).
- **`REGISTER` is not rate limited**: an attacker could create many accounts and burn CPU (bcrypt) and disk.
- **Per-IP blocking** can lock out many users behind one NAT (e.g. a campus network), and the block list is lost on restart.
- **Timing attack**: a login for a username that doesn't exist returns faster (bcrypt is skipped), so usernames can be guessed from response time. Fix: always run bcrypt against a dummy hash.

---

## 📚 What I Learned

- Networking basics: TCP, ports, the *3-way handshake* (seen live in Wireshark), *keep-alive*
- Go concurrency: goroutines, `sync.Mutex`, *race conditions* and TOCTOU
- Protocol design and input validation (*allowlist*, bounds checks, length limits)
- TLS 1.3: certificate vs. private key, the handshake, server identity verification, why `InsecureSkipVerify` is dangerous
- Password hashing vs. encryption, *salts*, why bcrypt is slow on purpose, bcrypt's 72-byte limit
- Rate limiting: per IP vs. per user vs. per connection, the *token bucket* algorithm
- Unexpected leaks: passwords can leak through **logs** (e.g. `fmt.Println(conn)` dumps the connection's buffer)
- Traffic analysis: Wireshark filters, *Follow TCP Stream*, *Decode As*, reading the SNI
- Load testing and measurement: percentiles, throughput, memory per connection

---

## ⚖️ Ethics

All sniffing was done **only on my own traffic** on `localhost`. Intercepting other people's networks without permission is illegal.
