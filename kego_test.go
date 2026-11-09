package kego

import (
	"fmt"
	"os"
	"testing"
)

var db Kego

func TestMain(m *testing.M) {
	dirName := "testdata"
	fmt.Println("init db")
	db = NewKego(dirName)
	exitVal := m.Run()
	os.RemoveAll(dirName)
	os.Exit(exitVal)
}

func TestGetSet(t *testing.T) {
	err := db.Set([]byte("name"), []byte("Alice"))
	if err != nil {
		t.Error(err)
	}

	val, err := db.Get([]byte("name"))
	if err != nil {
		t.Error(err)
	}

	if string(val) != "Alice" {
		t.Error("incorrect value: expected Alice, got", val)
	}
}
