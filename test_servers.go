package main

import (
	"fmt"
	"net/http"
)

// blueprint for any server
func StartServer(port string) {
	// localised mux for this server 
	mux := http.NewServeMux()

	// defining the route and inline handler function
	mux.HandleFunc("/", func (w http.ResponseWriter, r *http.Request) {
		// response to client with server's identity 
		fmt.Fprintf(w, "Hello from Backend Server %s\n", port)
	})

	fmt.Println("Starting Backend server on ", port)

	// binding call - sits on the TCP port forever 
	if err := http.ListenAndServe(port, mux); err != nil {
		fmt.Println("server failed: ", err)
	}
}

func main () {
	// array of backend ports 
	ports := []string{
		":2000", 
		":2001",
		":2002", 
		":2003",
	}

	// spin up 4 go routines 
	for _, port := range ports {
		go StartServer(port)
	}

	// 3. THE MAIN THREAD TRAP
	// If main() finishes, it instantly murders all background Goroutines.
	// We use an empty select block to freeze the main thread forever,
	// keeping the background servers alive.
	select {}	
}
