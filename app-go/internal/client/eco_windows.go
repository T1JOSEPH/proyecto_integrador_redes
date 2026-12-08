package client

import (
	"os"
	"syscall"
)

const ecoActivado = 0x0004

var setConsoleMode = syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")

// ocultarEco desactiva el eco de la consola. Devuelve nil si la entrada no es una consola.
func ocultarEco() func() {
	h := syscall.Handle(os.Stdin.Fd())
	var modo uint32
	if syscall.GetConsoleMode(h, &modo) != nil {
		return nil
	}
	if r, _, _ := setConsoleMode.Call(uintptr(h), uintptr(modo&^ecoActivado)); r == 0 {
		return nil
	}
	return func() { setConsoleMode.Call(uintptr(h), uintptr(modo)) }
}
