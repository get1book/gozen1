package netutil

import (
	"net/http"
	"testing"
	"time"
)

func BenchmarkCreateHTTPClient(b *testing.B) {
	concurrencyLevels := []int{1, 4, 8, 16, 32}

	for _, conc := range concurrencyLevels {
		b.Run("concurrency-"+string(rune('0'+conc)), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				client := CreateHTTPClient(conc)
				client.CloseIdleConnections()
			}
		})
	}
}

func TestHTTPClient_ConnectionPool(t *testing.T) {
	client := CreateHTTPClient(8)
	defer client.CloseIdleConnections()

	transport := client.Transport.(*http.Transport)

	if transport.MaxIdleConnsPerHost != 16 {
		t.Errorf("MaxIdleConnsPerHost = %d, want 16", transport.MaxIdleConnsPerHost)
	}
	if transport.MaxConnsPerHost != 16 {
		t.Errorf("MaxConnsPerHost = %d, want 16", transport.MaxConnsPerHost)
	}
	if transport.IdleConnTimeout != 90*time.Second {
		t.Errorf("IdleConnTimeout = %v, want 90s", transport.IdleConnTimeout)
	}
}