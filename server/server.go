package main

import (
	"fmt"
	"io"
	"log"
	"log/slog"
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
			slog.Error("Error accepting conn:", err)
			continue
		}

		go handleConnection(conn, db)
	}
}

func handleConnection(conn net.Conn, db *engine.DB) {
	defer conn.Close()

	for {
		message, err := ParseMessage(conn)
		if err == io.EOF {
			slog.Debug("connection closed")
			break
		}
		if err != nil {
			slog.Error("Parse error", "err", err)
			return
		}

		slog.Debug("message received", "msg", message)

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
				slog.Error("SET error:", "err", err)
				response = "-Error performing set\r\n"
			} else {
				response = "+OK\r\n"
			}
		case "GET":
			key := msg[1].(string)
			val, err := db.Get([]byte(key))
			if err != nil {
				slog.Error("GET error:", "err", err)
				response = "-Error performing get\r\n"
			} else {
				response = fmt.Sprintf("$%v\r\n%v\r\n", len(val), string(val))
			}
		case "DEL":
			deletedKeys := 0
			for i := 1; i < len(msg); i++ {
				key := msg[i].(string)
				err := db.Delete([]byte(key))
				if err == nil {
					deletedKeys += 1
				}
			}
			response = fmt.Sprintf(":%v\r\n", deletedKeys)
		default:
			response = "+OK\r\n"
		}

		_, err = conn.Write([]byte(response))
		if err != nil {
			slog.Error("Write error:", err)
		}
	}
}
