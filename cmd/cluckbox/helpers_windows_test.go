package main

import "github.com/caffinatedchicken/CluckBox/internal/winsys"

func processes() (map[uint32]string, error) { return winsys.Processes() }

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
