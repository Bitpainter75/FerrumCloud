// Package netguard prüft die Zieladresse ausgehender Verbindungen, die ein Konto anstößt
// (Titel von Lesezeichen holen, Seiten beobachten, Release-Dateien laden). Geprüft wird beim
// Verbinden, also nach der Namensauflösung: ein Name, der erst öffentlich und dann auf Loopback
// auflöst, kommt so nicht durch.
package netguard

import (
	"context"
	"errors"
	"fmt"
	"net"
	"syscall"
	"time"
)

// Policy gilt für einen Abruf.
type Policy struct {
	// Private erlaubt Adressen im Heimnetz (10/8, 172.16/12, 192.168/16, 100.64/10, fc00::/7).
	Private bool
	// Loopback ist nur für Tests (httptest lauscht auf 127.0.0.1).
	Loopback bool
}

// ErrRefused meldet eine verbotene Zieladresse.
var ErrRefused = errors.New("target address not allowed")

type policyKey struct{}

// WithPolicy legt die Regel für alle Verbindungen dieses Kontexts fest.
func WithPolicy(ctx context.Context, p Policy) context.Context {
	return context.WithValue(ctx, policyKey{}, p)
}

// PolicyFrom liest die Regel; ohne Regel gilt die strengste (nur öffentliche Adressen).
func PolicyFrom(ctx context.Context) Policy {
	p, _ := ctx.Value(policyKey{}).(Policy)
	return p
}

var cgnat = net.IPNet{IP: net.IPv4(100, 64, 0, 0).To4(), Mask: net.CIDRMask(10, 32)}

// Allowed entscheidet über eine Zieladresse. Immer verboten: Loopback (außer in Tests),
// link-local (169.254/16 und fe80::/10, damit auch Metadaten-Dienste von Cloud-Anbietern),
// unspezifiziert, 0/8, Broadcast, Multicast. Private Adressen nur mit Private.
func Allowed(ip net.IP, p Policy) bool {
	if ip == nil {
		return false
	}
	if ip4 := ip.To4(); ip4 != nil {
		ip = ip4
	}
	if ip.IsLoopback() {
		return p.Loopback
	}
	if ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() {
		return false
	}
	if len(ip) == net.IPv4len && (ip[0] == 0 || ip.Equal(net.IPv4bcast)) {
		return false
	}
	if ip.IsPrivate() || cgnat.Contains(ip) {
		return p.Private
	}
	return true
}

// DialContext liefert eine Wählfunktion für http.Transport, die jede Verbindung nach der Regel
// aus dem Kontext prüft.
func DialContext(timeout time.Duration) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		pol := PolicyFrom(ctx)
		d := net.Dialer{Timeout: timeout, Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			if !Allowed(net.ParseIP(host), pol) {
				return fmt.Errorf("%w: %s", ErrRefused, host)
			}
			return nil
		}}
		return d.DialContext(ctx, network, addr)
	}
}
