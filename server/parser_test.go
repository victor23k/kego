package main

import (
	"strings"
	"testing"
)

func TestParseArray(t *testing.T) {
	command := "*3\r\n$3\r\nSET\r\n$3\r\nkey\r\n$3\r\nval\r\n"

	reader := strings.NewReader(command)

	message, err := ParseMessage(reader)
	if err != nil {
		t.Error(err)
	}

	msg := message.([]interface{})

	if msg[0] != "SET" {
		t.Errorf("incorrect value: expected (SET) got (%v)", msg[0])
	}
	if msg[1] != "key" {
		t.Errorf("incorrect value: expected (key) got (%v)", msg[1])
	}
	if msg[2] != "val" {
		t.Errorf("incorrect value: expected (val) got (%v)", msg[2])
	}
}
