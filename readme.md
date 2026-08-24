# Layer 4 Load Balancer

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go)](https://go.dev/)
[![Proxy](https://img.shields.io/badge/Proxy-Layer_4-336699?style=for-the-badge)](#)

> *A raw network proxy that blindly shuttles bytes between clients and backends over TCP.*

## 🏗️ Engineering Showcase
- **Bidirectional Streaming:** Employs concurrent `io.Copy` wrappers to stream duplex bytes instantly between sockets.
- **Round Robin Physics:** Algorithmically distributes incoming connections across node clusters evenly.
- **Lock Contention Management:** Protects backend state permutations with `sync.Mutex` during high-velocity traffic.

## ⚙️ Tech Stack
- **Core:** Pure Go
- **Network:** `net.Dial` and `net.Listen`

## 🚀 Steps to Run
1. `git clone https://github.com/gummybearansh/layer-4-load-balancer.git`
2. `cd layer-4-load-balancer`
3. Spin up dummy cluster via `go run test_servers.go`
4. Boot the proxy via `go run main.go`

<br>
<div align="center">
  <img src="https://capsule-render.vercel.app/api?type=rect&color=timeGradient&height=80&text=Built%20by%20Gummybearansh:%20Building%20uncompromising%20backend%20infrastructure&fontSize=18&fontColor=ffffff&fontAlignY=50" width="100%"/>
</div>
