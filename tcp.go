package main 

import (
	"bufio"
	"fmt"
	"net"
	"log"
)

func main() {
	ln ,err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal("faild to listen: %v", err)
	}
	defer ln.Close()
	fmt.Println("Server is listening on port 8080...")

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println(err)
			continue
		}

		go func(c net.Conn) {
			defer c.Close()
			line, err := bufio.NewReader(c).ReadString('\n')
			if err != nil {
				log.Println(err)
				return
			}
			fmt.Println(c, "U said: %s", line)

		}(conn)
	}
}