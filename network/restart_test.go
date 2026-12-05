package network

import (
	"bytes"
	"crypto/ed25519"
	"testing"
	"time"

	"github.com/Arceliar/phony"
)

func TestRestartedNodeRejoinsWithoutBecomingRoot(t *testing.T) {
	var pubA, pubB ed25519.PublicKey
	var privA, privB ed25519.PrivateKey
	for pubA == nil || bytes.Compare(pubA, pubB) >= 0 {
		pubA, privA, _ = ed25519.GenerateKey(nil)
		pubB, privB, _ = ed25519.GenerateKey(nil)
	}
	a, _ := NewPacketConn(privA)
	defer a.Close()
	b, _ := NewPacketConn(privB)
	cA, cB := newDummyConn(pubA, pubB)
	go a.HandleConn(pubB, cA, 0)
	go b.HandleConn(pubA, cB, 0)
	waitForRoot([]*PacketConn{a, b}, 30*time.Second)
	// A node that has been up for a while has refreshed its info a few
	// times, so the network remembers a higher seq than a fresh start uses.
	var seq uint64
	for seq < 4 {
		phony.Block(&b.core.router, func() {
			b.core.router.refresh = true
		})
		time.Sleep(1500 * time.Millisecond)
		phony.Block(&b.core.router, func() {
			seq = b.core.router.infos[b.core.crypto.publicKey].seq
		})
	}
	b.Close()
	cA.Close()

	again, _ := NewPacketConn(privB)
	defer again.Close()
	cA, cB = newDummyConn(pubA, pubB)
	defer cA.Close()
	go a.HandleConn(pubB, cA, 0)
	go again.HandleConn(pubA, cB, 0)

	self := again.core.crypto.publicKey
	var info routerInfo
	for end := time.Now().Add(4 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		phony.Block(&again.core.router, func() {
			info = again.core.router.infos[self]
		})
		if info.seq > 1 && info.parent == self {
			t.Fatalf("the restarted node became root at seq %d", info.seq)
		}
	}
	if info.parent != a.core.crypto.publicKey {
		t.Fatalf("the restarted node did not rejoin under its peer")
	}
}
