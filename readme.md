# Layer 4 TCP Load Balancer

A high-performance, raw network proxy written in pure Go.

Unlike Layer 7 proxies that inspect HTTP headers and URLs, this engine operates strictly at Layer 4 of the OSI model. It intercepts raw TCP connections and blindly shuttles bytes between the client and backend servers in real-time. It is built to understand the low-level physics of socket manipulation, concurrency bottlenecks, and distributed load distribution.

## ⚡ Core Architecture

- **TCP Socket Manipulation:** Binds directly to `net.Listen` to accept incoming connections, instantly dialing a new `net.Dial` connection to a backend server.
- **Bidirectional Goroutine Pumps:** Uses `io.Copy` wrapped in asynchronous Goroutines to simultaneously stream bytes from Client -> Backend and Backend -> Client without blocking the main thread.
- **Round Robin State Engine:** Evenly distributes traffic across a cluster of backend servers.
- **Lock Contention Management:** Protects the Round Robin mathematical state using `sync.Mutex`, ensuring zero race conditions even when thousands of simultaneous Goroutines attempt to route traffic at the exact same microsecond.

## 🛠️ Usage & Installation

**1. Clone the repository**

```bash
git clone [https://github.com/gummybearansh/layer-4-load-balancer.git](https://github.com/gummybearansh/layer-4-load-balancer.git)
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

## 📡 Testing the Cluster

To prove the Round Robin distribution physics, a `test_servers.go` cluster script is included.
In a separate terminal, spin up the dummy cluster:

```bash
go run test_servers.go
```

Then, hit the Load Balancer with a rapid sequence of requests:

```bash
for i in {1..4}; do curl http://localhost:3000; done
```

## 👤 Author

**Ansh Lachhwani**

- Building uncompromising backend infrastructure.
