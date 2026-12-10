//go:build recomp

// Command pdengine is the engine library the native hosts link
// (-buildmode=c-archive or c-shared). It keeps the ABI of the Pinball
// Fantasies hosts (abi.h), so their macOS and Android code is reused.
// This build runs the translated game (build tag recomp, see
// docs/recomp.md) and stays private.
package main

/*
#include "abi.h"
#include <stdlib.h>
#include <string.h>
static void pf_deliver(pf_pcm_sink sink, void *ctx, const uint8_t *p, uint32_t n) {
 if (sink) sink(ctx,p,n);
}
*/
import "C"
import (
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"unsafe"

	"pinballdreams/build/gen/pd"
	"pinballdreams/build/gen/pd2"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/engine"
	"pinballdreams/internal/x86"
)

var programs = engine.Programs{
	PD:  dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
	PD2: dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
}

type instance struct {
	mu       sync.Mutex
	engine   *engine.Engine
	state    string
	frame    unsafe.Pointer
	capacity int
	crt      bool
}

var registry = struct {
	sync.Mutex
	next      uint64
	instances map[uint64]*instance
}{instances: make(map[uint64]*instance)}

func invoke(handle C.uint64_t, f func(*instance) C.int32_t) C.int32_t {
	registry.Lock()
	i := registry.instances[uint64(handle)]
	registry.Unlock()
	if i == nil {
		return C.PF_INVALID
	}
	if !i.mu.TryLock() {
		return C.PF_BUSY
	}
	defer i.mu.Unlock()
	if i.engine == nil {
		return C.PF_INVALID
	}
	return f(i)
}

func result(err error) C.int32_t {
	if err != nil {
		return C.PF_ERROR
	}
	return C.PF_OK
}

// the table played last is kept in the state folder
func savedTable(state string) int {
	b, err := os.ReadFile(filepath.Join(state, "table.txt"))
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(string(b))
	if err != nil || n < 0 || n >= engine.TableCount {
		return 0
	}
	return n
}

func saveTable(state string, n int) {
	os.WriteFile(filepath.Join(state, "table.txt"), []byte(strconv.Itoa(n)), 0o600)
}

//export pf_engine_abi_version
func pf_engine_abi_version() C.int32_t { return C.PF_ABI_VERSION }

//export pf_engine_create
func pf_engine_create(data, state *C.char, ns C.int64_t, message *C.char, capacity C.uint32_t) C.uint64_t {
	if message != nil && capacity > 0 {
		*message = 0
	}
	if data == nil || state == nil {
		return 0
	}
	st := C.GoString(state)
	e, err := engine.Load(programs, C.GoString(data), savedTable(st), int64(ns))
	if err != nil {
		if message != nil && capacity > 0 {
			b := unsafe.Slice((*byte)(unsafe.Pointer(message)), int(capacity))
			n := copy(b[:len(b)-1], err.Error())
			b[n] = 0
		}
		return 0
	}
	registry.Lock()
	defer registry.Unlock()
	registry.next++
	h := registry.next
	registry.instances[h] = &instance{engine: e, state: st}
	return C.uint64_t(h)
}

//export pf_engine_destroy
func pf_engine_destroy(h C.uint64_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t {
		i.engine.Destroy()
		i.engine = nil
		C.free(i.frame)
		i.frame = nil
		registry.Lock()
		delete(registry.instances, uint64(h))
		registry.Unlock()
		return C.PF_OK
	})
}

//export pf_engine_suspend
func pf_engine_suspend(h C.uint64_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { i.engine.Suspended = true; return C.PF_OK })
}

//export pf_engine_resume
func pf_engine_resume(h C.uint64_t, ns C.int64_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t {
		i.engine.Advance(int64(ns), nil) // re-anchors the clock while suspended
		i.engine.Suspended = false
		return C.PF_OK
	})
}

//export pf_engine_set_action
func pf_engine_set_action(h C.uint64_t, a C.uint32_t, down C.int32_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { return result(i.engine.SetAction(engine.Action(a), down != 0)) })
}

//export pf_engine_key
func pf_engine_key(h C.uint64_t, k C.uint8_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t {
		before := i.engine.Table()
		i.engine.Key(uint8(k))
		if t := i.engine.Table(); t != before {
			saveTable(i.state, t)
		}
		return C.PF_OK
	})
}

//export pf_engine_release
func pf_engine_release(h C.uint64_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { return C.PF_OK })
}

// Gamepad: shoulders and triggers are the flippers, A or Down the plunger,
// B or Y a nudge, Start the first player's game.
//
//export pf_engine_gamepad
func pf_engine_gamepad(h C.uint64_t, kind, a, b C.int32_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t {
		if kind == 1 {
			act := engine.Left
			if a == 5 {
				act = engine.Right
			}
			i.engine.SetAction(act, b > 8000)
			return C.PF_OK
		}
		if kind != 0 {
			return C.PF_OK
		}
		down := b != 0
		switch a {
		case 9, 15:
			i.engine.SetAction(engine.Left, down)
		case 10, 16:
			i.engine.SetAction(engine.Right, down)
		case 0, 12:
			i.engine.SetAction(engine.Spring, down)
		case 1, 3:
			i.engine.SetAction(engine.Tilt, down)
		case 6:
			if down {
				i.engine.Key(0x3B)
			}
		case 4:
			if down {
				i.engine.Key(0x01)
			}
		}
		return C.PF_OK
	})
}

//export pf_engine_plunger_delta
func pf_engine_plunger_delta(h C.uint64_t, d C.int32_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { return C.PF_OK })
}

//export pf_engine_plunger_target
func pf_engine_plunger_target(h C.uint64_t, target C.int32_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { return C.PF_OK })
}

//export pf_engine_plunger_fire
func pf_engine_plunger_fire(h C.uint64_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { return C.PF_OK })
}

//export pf_engine_advance
func pf_engine_advance(h C.uint64_t, ns C.int64_t, sink C.pf_pcm_sink, ctx unsafe.Pointer) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t {
		i.engine.Advance(int64(ns), func(p []byte) {
			if len(p) > 0 {
				C.pf_deliver(sink, ctx, (*C.uint8_t)(unsafe.Pointer(&p[0])), C.uint32_t(len(p)))
			}
		})
		return C.PF_OK
	})
}

//export pf_engine_frame
func pf_engine_frame(h C.uint64_t, p **C.uint8_t, w, height, stride *C.int32_t) C.int32_t {
	if p == nil || w == nil || height == nil || stride == nil {
		return C.PF_INVALID
	}
	return invoke(h, func(i *instance) C.int32_t {
		frame := i.engine.Frame()
		n := len(frame.Pix)
		if n > i.capacity {
			buf := C.realloc(i.frame, C.size_t(n))
			if buf == nil {
				return C.PF_ERROR
			}
			i.frame, i.capacity = buf, n
		}
		if n > 0 {
			C.memcpy(i.frame, unsafe.Pointer(&frame.Pix[0]), C.size_t(n))
		}
		*p = (*C.uint8_t)(i.frame)
		*w, *height = C.int32_t(frame.Rect.Dx()), C.int32_t(frame.Rect.Dy())
		*stride = C.int32_t(frame.Stride)
		return C.PF_OK
	})
}

//export pf_engine_set_crt_support
func pf_engine_set_crt_support(h C.uint64_t, supported C.int32_t) C.int32_t {
	return invoke(h, func(i *instance) C.int32_t { i.crt = supported != 0; return C.PF_OK })
}

//export pf_engine_set_presentation
func pf_engine_set_presentation(h C.uint64_t, full C.int32_t) C.int32_t {
	if full != 0 && full != 1 {
		return C.PF_INVALID
	}
	return invoke(h, func(i *instance) C.int32_t { return C.PF_OK })
}

//export pf_engine_state
func pf_engine_state(h C.uint64_t, tick *C.uint64_t, mode, table, flags *C.uint32_t) C.int32_t {
	if tick == nil || mode == nil || table == nil || flags == nil {
		return C.PF_INVALID
	}
	return invoke(h, func(i *instance) C.int32_t {
		t, m, tb, quit := i.engine.State()
		*tick, *mode, *table, *flags = C.uint64_t(t), C.uint32_t(m), C.uint32_t(tb), 0
		if i.engine.Suspended {
			*flags |= 1
		}
		if quit {
			*flags |= 2
		}
		return C.PF_OK
	})
}

func main() {}
