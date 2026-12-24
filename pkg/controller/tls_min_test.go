package controller

import (
	"crypto/tls"
	"testing"

	xcerts "github.com/minio/pkg/certs"
)

func TestTLSMinVersion(t *testing.T) {
	controller := &Controller{}
	for value, want := range map[string]uint16{"": tls.VersionTLS12, "1.2": tls.VersionTLS12, "1.3": tls.VersionTLS13} {
		t.Setenv(envVuTLSMin, value)
		if got := controller.createTLSConfig(&xcerts.Manager{}).MinVersion; got != want {
			t.Errorf("%s=%q: minimum %x, want %x", envVuTLSMin, value, got, want)
		}
	}
	if _, err := tlsMinVersion("1.1"); err == nil {
		t.Error("a wrong value was accepted")
	}
}
