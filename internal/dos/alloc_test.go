package dos

import "testing"

// Freed blocks are given out again: the history screens allocate and free
// 64 KB at every page, and quit with "not enough memory" after a few
// pages when memory is never given back.
func TestAllocFree(t *testing.T) {
	m := &Machine{allocNext: 0x2000}
	for i := 0; i < 100; i++ {
		a, ok := m.alloc(0x1001)
		if !ok {
			t.Fatalf("allocation %d failed", i)
		}
		if !m.free(a) {
			t.Fatalf("free %04X failed", a)
		}
	}
	a, _ := m.alloc(0x100)
	b, _ := m.alloc(0x100)
	m.free(a)
	if c, _ := m.alloc(0x80); c != a {
		t.Fatalf("first fit gave %04X, want the freed %04X", c, a)
	}
	if ok, _ := m.resize(b, 0x200); !ok {
		t.Fatal("the last block does not grow")
	}
	if _, ok := m.alloc(memTop); ok {
		t.Fatal("allocated more than there is")
	}
	if m.free(0x9000) {
		t.Fatal("freed a block that was never allocated")
	}
}
