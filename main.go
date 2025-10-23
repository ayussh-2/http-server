package main

import (
	"fmt"
	"net"
	"strconv"
	"time"
	"tinyhttpd/http"
	"tinyhttpd/utils"
)



func handleClient(conn net.Conn){

	defer conn.Close()
	
	start := time.Now()
	req,err := http.ParseRequest(conn)
	if err!=nil{
		 fmt.Printf("failed to read request: %v\n", err)
		 return
	}

	response := "HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\n\r\nHello World!"
	conn.Write([]byte(response))

	duration := time.Since(start)
	responseSize := len(response)

	fmt.Printf("%s %s %s %.2fms - %dB\n",
		req.Method,
		req.Path,
		utils.ColorStatus(200),
		float64(duration.Microseconds())/1000.0,
		responseSize,
	)
	
}


func main() {

	port := ":" + strconv.Itoa(utils.PORT) //string from int

	listener, err := net.Listen("tcp", port)
	if err != nil {
		fmt.Println("Error starting the server: ",err)
	}

	fmt.Println("Server has started at port "+port)
	
	// infinite loop to accept connections
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("error accepting connection:: ",err)
			continue // error aaye lekin server baaki ka connection accept kare
		}

		handleClient(conn)
}


	
}
