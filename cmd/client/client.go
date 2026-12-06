package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"pengo/protocol"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Fprint(os.Stderr, "Welcome to Pengo client!\n")
	fmt.Print("pengo> ")
	input, err := reader.ReadString('\n')
	if err != nil {
		log.Println(err)
	}

	method, host, reqPath, headers, err := parseInput(input)
	if err != nil {
		fmt.Print(err)
		return
	}

	response, err := protocol.Fetch(protocol.Request{
		Method:      method,
		Host:        host,
		RequestPath: reqPath,
		Headers:     &headers,
	})
	if err != nil {
		fmt.Print(err)
		return
	}
	fmt.Print(response.Version + "\n" + response.Status + "\n" + string(response.Body) + "\n")
}
