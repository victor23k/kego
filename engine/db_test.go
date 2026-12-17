package engine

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

func TestDelete(t *testing.T) {
	db := initDB(t)

	err := db.Set([]byte("name"), []byte("Alice"))
	if err != nil {
		t.Error(err)
	}

	err = db.Delete([]byte("name"))
	if err != nil {
		t.Error(err)
	}

	val, err := db.Get([]byte("name"))
	if err != nil {
		t.Error(err)
	}

	if val != nil {
		t.Error("incorrect value: expected name key to be deleted, got", val)
	}
}

func TestRecover(t *testing.T) {
	db := initDB(t)
	defer db.Close()

	err := db.Set([]byte("name"), []byte("Alice"))
	if err != nil {
		t.Error(err)
	}
	val, err := db.Get([]byte("name"))
	if err != nil {
		t.Error(err)
	}

	db2 := initDB(t)
	defer db2.Close()

	valAfterRecovery, err := db2.Get([]byte("name"))
	if err != nil {
		t.Error(err)
	}

	if string(val) != string(valAfterRecovery) {
		t.Errorf("incorrect value: expected %v, got %v", val, valAfterRecovery)
	}
}

func initDB(t *testing.T) *DB {
	return NewDB(dirName)
}
