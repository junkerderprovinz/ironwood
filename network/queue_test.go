package network

import (
	"crypto/ed25519"
	"testing"
	"time"
)

func TestPeerQueueSizeKeepsPacketsAReaderHasNotTakenYet(t *testing.T) {
	const (
		maxMessage = 128 << 10
		packetSize = 60 << 10
		packets    = 32
	)
	pubA, privA, _ := ed25519.GenerateKey(nil)
	pubB, privB, _ := ed25519.GenerateKey(nil)
	a, _ := NewPacketConn(privA, WithPeerMaxMessageSize(maxMessage), WithPeerQueueSize(4<<20))
	b, _ := NewPacketConn(privB, WithPeerMaxMessageSize(maxMessage), WithPeerQueueSize(4<<20))
	defer a.Close()
	defer b.Close()
	cA, cB := newDummyConn(pubA, pubB)
	defer cA.Close()
	defer cB.Close()
	go a.HandleConn(pubB, cA, 0)
	go b.HandleConn(pubA, cB, 0)
	waitForRoot([]*PacketConn{a, b}, 30*time.Second)

	got := make(chan int, packets+16)
	ready := make(chan struct{})
	go func() {
		buf := make([]byte, maxMessage)
		n, _, err := b.ReadFrom(buf)
		if err != nil {
			return
		}
		got <- n
		<-ready
		for {
			n, _, err := b.ReadFrom(buf)
			if err != nil {
				return
			}
			got <- n
		}
	}()
	addrB := b.LocalAddr()
	deadline := time.After(10 * time.Second)
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
probe:
	for {
		if _, err := a.WriteTo([]byte("probe"), addrB); err != nil {
			t.Fatal(err)
		}
		select {
		case <-got:
			break probe
		case <-tick.C:
		case <-deadline:
			t.Fatal("no path between the nodes")
		}
	}

	msg := make([]byte, packetSize)
	for range packets {
		if _, err := a.WriteTo(msg, addrB); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond)
	close(ready)

	count := 0
	timeout := time.After(2 * time.Second)
	for {
		select {
		case n := <-got:
			if n == packetSize {
				count++
			}
		case <-timeout:
			if count != packets {
				t.Fatalf("reader got %d of %d packets", count, packets)
			}
			return
		}
	}
}
