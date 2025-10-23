package main

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"tinyhttpd/utils"
)



func handleClient(conn net.Conn){
defer conn.Close()
	
	clientAddr := conn.RemoteAddr().String()
	fmt.Println("Client connected:", clientAddr)

	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n') // reads every line 

		if err != nil {
			fmt.Println("Client disconnected:", clientAddr)
			return
		}

		fmt.Printf("Received from %s: %s", clientAddr, message)

		_, err = conn.Write([]byte("You said: " + message))
		if err != nil {
			fmt.Println("Error writing to client:", err)
			return
		}
	}
	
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
