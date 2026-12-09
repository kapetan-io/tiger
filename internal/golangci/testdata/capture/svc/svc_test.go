package svc

import "os"

func helper() error {
	_, err := os.Stat("x")
	return err
}
