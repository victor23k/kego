package kego

import (
	"os"
	"testing"
)

const dirName = "testdata"

func TestMain(m *testing.M) {
	exitVal := m.Run()
	os.RemoveAll(dirName)
	os.Exit(exitVal)
}

func TestGetSet(t *testing.T) {
	db := initDB(t)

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

func TestRecover(t *testing.T) {
	db := initDB(t)
	defer db.Close()

	_ = db.Set([]byte("name"), []byte("Alice"))
	val, _ := db.Get([]byte("name"))

	db2 := initDB(t)
	defer db2.Close()

	valAfterRecovery, _ := db2.Get([]byte("name"))

	if string(val) != string(valAfterRecovery) {
		t.Errorf("incorrect value: expected %v, got %v", val, valAfterRecovery)
	}
}

func initDB(t *testing.T) *Kego {
	return NewKego(dirName)
}
