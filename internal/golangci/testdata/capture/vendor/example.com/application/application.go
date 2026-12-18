package application

import "os"

func Open() error { _, err := os.Open("x"); return err }
