package encrypted

import (
	"testing"
	"time"
)

func testSession() *sessionInfo {
	var ed edPub
	current, _ := newBoxKeys()
	next, _ := newBoxKeys()
	return newSession(&ed, current, next, 1)
}

// Two inits can arrive within a second, and each one moves our keys on, so
// the remote side has to take the second ack too.
func TestSecondAckInASecondOutranksTheFirst(t *testing.T) {
	info := testSession()
	first := info._newAck()
	if second := info._newAck(); second.seq <= first.seq {
		t.Fatalf("second ack has seq %d, the first had %d", second.seq, first.seq)
	}
}

func TestAckSeqStaysWithinASecondOfTheClock(t *testing.T) {
	info := testSession()
	for range 100 {
		if ack := info._newAck(); ack.seq > uint64(time.Now().Unix())+1 {
			t.Fatalf("ack seq %d runs ahead of the clock", ack.seq)
		}
	}
}

func TestInitSeqFollowsTheClock(t *testing.T) {
	info := testSession()
	info._newAck()
	info._newAck()
	if init := info._newInit(); init.seq > uint64(time.Now().Unix()) {
		t.Fatalf("init seq %d is ahead of the clock", init.seq)
	}
}
