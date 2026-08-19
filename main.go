package main

import (
	"fmt"
	"io"
	"net"
	"sync"
)

type LoadBalancer struct {
	Backends []string
	Counter int
	Mutex sync.Mutex // lock the counter to avoid race conditions on server
}

// constructor
func NewLoadBalancer(backends []string) *LoadBalancer{
	return &LoadBalancer{
		Backends: backends,
		Counter: 0,
	}
}

func (lb *LoadBalancer) GetNextBackend() string {
	// lock the counter 
	lb.Mutex.Lock()
	defer lb.Mutex.Unlock()

	// get the next backend 
	idx := lb.Counter % len(lb.Backends)
	lb.Counter ++;
	// also reset the counter if it's gone too far
	// if lb.Counter == math.MaxInt {
	// 	lb.Counter = 0
	// }
	// in 64 bit system - int is 64 bit - if sys got 100,000 request per second - it would take 3 million years to hit this xd

	return lb.Backends[idx];
}

func main(){
	listener, err := net.Listen("tcp", ":3000")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer listener.Close()

	backends := []string{
		"127.0.0.1:2000",
		"127.0.0.1:2001",
		"127.0.0.1:2002",
		"127.0.0.1:2003",
	}

	lb := NewLoadBalancer(backends)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println(err)
			return;
		}


		go handleConnection(conn, lb);
	}
}

func handleConnection(conn net.Conn, lb *LoadBalancer){
	backendAddr := lb.GetNextBackend();

	// connect to this backend 
	backendConn, err := net.Dial("tcp", backendAddr)
	if err != nil {
		// connection failed 
		fmt.Println(err);
		// cllose the main connection as well 
		conn.Close()
		return
	}
	

	// need to copy stream byte by byte from backend -> client 
	// and client -> backend - tcp is bidirectional - need to do this simulatneiously
	// io.copy is blocking - the thread running it will be stuck until the tcp connection closes 
	// so to make bidriectional copying possible - we put one side of copying in a go routine
	go func(){
		io.Copy(conn, backendConn) // this virtual thread is now stuck copying from client -> backend
	}()
	io.Copy(backendConn, conn) // the main thread is doing the backend -> client copying simultaneously now 

	conn.Close()
}
