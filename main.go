package main

import (
	"fmt"
	"net"
	"strconv"
	"time"
	"tinyhttpd/http"
	"tinyhttpd/utils"
)



func handleClient(conn net.Conn) {
	defer conn.Close()

	start := time.Now()
	req, err := http.ParseRequest(conn)
	duration := time.Since(start)

	var response *http.HTTPResponse

	if err != nil {
		fmt.Printf("failed to read request: %v\n", err)
		response = http.HandleResponse("")
	} else {
		response = http.HandleResponse("hello")
	}

	conn.Write([]byte(response.String()))

	fmt.Printf("%s %s %s %.2fms\n",
		req.Method,
		req.Path,
		utils.ColorStatus(response.StatusCode),
		float64(duration.Microseconds())/1000.0,
	)
}



func main() {

	port := ":" + strconv.Itoa(utils.PORT)

	listener, err := net.Listen("tcp", port)
	if err != nil {
		fmt.Println("Error starting the server: ",err)
	}

	fmt.Println("Server has started at: http://localhost"+port)
	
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
