package main

import (
	"fmt"
	"net"
	"strconv"
	"tinyhttpd/utils"
)



func handleClient(conn net.Conn){
defer conn.Close()
	
	clientAddr := conn.RemoteAddr().String()
	fmt.Println("Client connected:", clientAddr)
	
	conn.Write([]byte("Hello from server!\n"))
}


func main() {

	port := ":" + strconv.Itoa(utils.PORT) //string from int

	listener, err := net.Listen("tcp", port)
	if err != nil {
		fmt.Println("Error starting the server: ",err)
	}

	fmt.Println("server has started at port "+port)
	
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
