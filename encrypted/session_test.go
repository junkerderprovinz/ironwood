package encrypted

import "testing"

// _resetTimer runs for every packet sent or received, so it should rearm the
// existing timer rather than allocate a new one.
func TestResetTimerReusesTimer(t *testing.T) {
	info := new(sessionInfo)
	info._resetTimer()
	defer info.timer.Stop()
	if allocs := testing.AllocsPerRun(100, info._resetTimer); allocs != 0 {
		t.Fatalf("_resetTimer allocated %v times per call, want 0", allocs)
	}
}

func BenchmarkResetTimer(b *testing.B) {
	info := new(sessionInfo)
	info._resetTimer()
	defer info.timer.Stop()
	b.ReportAllocs()
	for b.Loop() {
		info._resetTimer()
	}
}
