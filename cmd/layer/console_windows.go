package main

import "syscall"

func hideConsole() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	free := kernel32.NewProc("FreeConsole")
	_, _, _ = free.Call()
}
