// gencert crea un certificado autofirmado de prueba para las direcciones indicadas.
// Uso: go run ./cmd/gencert 192.168.1.10 localhost
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"log"
	"math/big"
	"net"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Uso: go run ./cmd/gencert <IP o nombre> [más direcciones]")
	}
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatal(err)
	}
	serie, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		log.Fatal(err)
	}
	t := &x509.Certificate{
		SerialNumber: serie,
		Subject:      pkix.Name{CommonName: "ConectaPyme (pruebas)"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(0, 3, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IsCA:         true, BasicConstraintsValid: true,
	}
	for _, h := range os.Args[1:] {
		if ip := net.ParseIP(h); ip != nil {
			t.IPAddresses = append(t.IPAddresses, ip)
		} else {
			t.DNSNames = append(t.DNSNames, h)
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, t, t, &clave.PublicKey, clave)
	if err != nil {
		log.Fatal(err)
	}
	k, err := x509.MarshalECPrivateKey(clave)
	if err != nil {
		log.Fatal(err)
	}
	escribir := func(ruta, tipo string, b []byte) {
		if err := os.WriteFile(ruta, pem.EncodeToMemory(&pem.Block{Type: tipo, Bytes: b}), 0o600); err != nil {
			log.Fatal(err)
		}
	}
	escribir("cert.pem", "CERTIFICATE", der)
	escribir("key.pem", "EC PRIVATE KEY", k)
	log.Println("Creados cert.pem (se copia a los clientes) y key.pem (se queda en el servidor)")
}
