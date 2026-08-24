# Layer 4 TCP Load Balancer ⚖️

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go)](https://go.dev/)
[![OSI Model](https://img.shields.io/badge/OSI_Model-Layer_4-336699?style=for-the-badge)](#)
[![Networking](https://img.shields.io/badge/Networking-TCP_Proxy-FFD700?style=for-the-badge)](#)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg?style=for-the-badge)](https://opensource.org/licenses/MIT)

A high-performance, raw network proxy written in pure Go. Unlike Layer 7 proxies that inspect HTTP headers and URLs, this engine operates strictly at Layer 4 of the OSI model. 

It intercepts raw TCP connections and blindly shuttles bytes between the client and backend servers in real-time. It is built to understand the low-level physics of socket manipulation, concurrency bottlenecks, and distributed load distribution.

## 🚀 The Tech Real: How it Works

This architecture relies on robust IO streaming and synchronized state mutation:

- **TCP Socket Manipulation:** Binds directly to `net.Listen` to accept incoming connections, instantly dialing a new `net.Dial` connection to an upstream backend server.
- **Bidirectional Goroutine Pumps:** Uses `io.Copy` wrapped in asynchronous Goroutines to simultaneously stream bytes from `Client -> Backend` and `Backend -> Client` without blocking the main thread.
- **Round Robin State Engine:** Evenly distributes traffic across a cluster of backend servers algorithmically.
- **Lock Contention Management:** Protects the Round Robin mathematical state using `sync.Mutex`, ensuring zero race conditions even when thousands of simultaneous Goroutines attempt to route traffic at the exact same microsecond.

## ⚡ Tech Stack

- **Backend System:** Pure `Go`.
- **Concurrency primitives:** High density Goroutines and `sync.Mutex` state locks.
- **Stream I/O:** `io.Copy` for native, optimized byte transfer streams.

## 🛠️ Quick Start

**1. Clone the repository**
```bash
git clone https://github.com/gummybearansh/layer-4-load-balancer.git
cd layer-4-load-balancer
```

**2. Configure Backend Servers**
Inside `main.go`, update the `backends` slice with the IP addresses and ports of your target cluster:
```go
backends := []string{
    "127.0.0.1:2000",
    "127.0.0.1:2001",
}
```

**3. Boot the Load Balancer**
```bash
go run main.go
```
_The proxy will listen on `:3000` and immediately begin routing traffic._

## 🎮 Interacting with the System

To prove the Round Robin distribution physics, a `test_servers.go` cluster script is included. 

1. Spin up the dummy cluster in a separate terminal window:
```bash
go run test_servers.go
```

2. Hit the Load Balancer with a rapid sequence of requests to watch the distribution in real-time:
```bash
for i in {1..4}; do curl http://localhost:3000; done
```

<br>
<div align="center">
  <img src="https://capsule-render.vercel.app/api?type=waving&color=timeGradient&height=120&section=footer&text=Built%20by%20Gummybearansh:%20Building%20uncompromising%20backend%20infrastructure&fontSize=24&fontAlignY=38&animation=fadeIn" width="100%"/>
</div>
