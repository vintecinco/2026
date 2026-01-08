package main

import (
	"errors"
	"fmt"
)

type DB struct {
	opened bool
}

func open() *DB {
	db := new(DB)
	db.opened = true
	fmt.Println("Connection Open!")
	return db
}

func save(db *DB) error {
	if !db.opened {
		return errors.New("connection is closed")
	}
	fmt.Println("data is saved")
	return nil
}

func close(db *DB) {
	db.opened = false
}

func main() {
	db := open()
	defer close(db)

	err := save(db)
	fmt.Println(err)
}
