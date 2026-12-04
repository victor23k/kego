package main

import (
	"fmt"
	"log"
	"net"
	"victor23k/kego/engine"
)

func main() {
	db := engine.NewDB("db")
	defer db.Close()

	listener, err := net.Listen("tcp", ":7023")
	if err != nil {
		log.Fatal("Error opening tcp listen server:", err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting conn:", err)
			continue
		}

		go handleConnection(conn, db)
	}
}

func handleConnection(conn net.Conn, db *engine.DB) {
	defer conn.Close()

	for {
		message, err := ParseMessage(conn)
		if err != nil {
			log.Println("Parse error:", err)
			return
		}

		log.Printf("received: %v\n", message)

		msg := message.([]interface{})
		var response string

		switch msg[0] {
		case "PING":
			if len(msg) == 1 {
				response = "+PONG\r\n"
			} else if len(msg) == 2 {
				response = fmt.Sprintf("+PONG %v\r\n", msg[1].(string))
			} else {
				response = "-Unexpected PING format\r\n"
			}
		case "SET":
			if len(msg) != 3 {
				response = "-Expected [SET key value]\r\n"
				break
			}
			key := msg[1].(string)
			val := msg[2].(string)
			err = db.Set([]byte(key), []byte(val))
			if err != nil {
				log.Println("SET error:", err)
				response = "-Error performing set\r\n"
			} else {
				response = "+OK\r\n"
			}
		case "GET":
			key := msg[1].(string)
			val, err := db.Get([]byte(key))
			log.Printf("value: %v\n", string(val))
			if err != nil {
				log.Println("GET error:", err)
				response = "-Error performing get\r\n"
			} else {
				response = fmt.Sprintf("$%v\r\n%v\r\n", len(val), string(val))
			}
		default:
			response = "+OK\r\n"
		}

		_, err = conn.Write([]byte(response))
		if err != nil {
			log.Println("Write error:", err)
		}
	}
}
