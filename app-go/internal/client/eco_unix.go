//go:build !windows

package client

import (
	"os"
	"os/exec"
)

func stty(arg string) error {
	cmd := exec.Command("stty", arg)
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

// ocultarEco desactiva el eco de la terminal. Devuelve nil si la entrada no es una terminal.
func ocultarEco() func() {
	if stty("-echo") != nil {
		return nil
	}
	return func() {
		if err := stty("echo"); err != nil {
			os.Stderr.WriteString("No se pudo restaurar la terminal; escriba: stty echo\n")
		}
	}
}
