package main

import (
	"encoding/binary"
	"math"
	"net/http"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

var (
	ole   = syscall.NewLazyDLL(os.Getenv("SystemRoot") + `\System32\ole32.dll`)
	cls   = guid{0xbcde0395, 0xe52f, 0x467c, [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
	enum  = guid{0xa95664d2, 0x9614, 0x4f35, [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
	audio = guid{0x1cb9ad4c, 0xdbfa, 0x4c32, [8]byte{0xb1, 0x78, 0xc2, 0xf5, 0x68, 0xa7, 0x03, 0xb2}}
	capid = guid{0xc8adbd64, 0xe71e, 0x48a0, [8]byte{0xa4, 0xde, 0x18, 0x5c, 0x39, 0x5c, 0xd3, 0x17}}
)

type obj struct{ v *[16]uintptr }

//go:uintptrescapes
func (o *obj) call(i int, args ...uintptr) bool {
	a := append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)
	hr, _, _ := syscall.SyscallN(o.v[i], a...)
	runtime.KeepAlive(o)
	return int32(hr) >= 0
}
func (o *obj) drop() {
	if o != nil {
		o.call(2)
	}
}

type input struct {
	client, reader               *obj
	rate, stride, ch, bits, kind int
	phase                        int
	sum                          float64
	samples                      int
	queue                        []float32
}

func (s *input) close() {
	if s == nil {
		return
	}
	if s.client != nil {
		s.client.call(11)
	}
	s.reader.drop()
	s.client.drop()
}
func openInput(e *obj, flow uintptr, device string) *input {
	var dev *obj
	if flow==1 && device!="" {
        _,dev=microphones(e,device)
        if dev==nil{return nil}
    } else if !e.call(4, flow, 0, uintptr(unsafe.Pointer(&dev))) {
		return nil
	}
	defer dev.drop()
	s := new(input)
	ok := false
	defer func() {
		if !ok {
			s.close()
		}
	}()
	if !dev.call(3, uintptr(unsafe.Pointer(&audio)), 23, 0, uintptr(unsafe.Pointer(&s.client))) {
		return nil
	}
	var ptr *byte
	if !s.client.call(8, uintptr(unsafe.Pointer(&ptr))) {
		return nil
	}
	defer ole.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(ptr)))
	b := unsafe.Slice(ptr, 18)
	u := binary.LittleEndian
	s.kind = int(u.Uint16(b))
	s.ch = int(u.Uint16(b[2:]))
	s.rate = int(u.Uint32(b[4:]))
	s.stride = int(u.Uint16(b[12:]))
	s.bits = int(u.Uint16(b[14:]))
	if s.kind == 65534 && u.Uint16(b[16:]) >= 22 {
		s.kind = int(u.Uint16(unsafe.Slice(ptr, 26)[24:]))
	}
	if s.ch < 1 || s.rate < 8000 || s.stride < s.ch*s.bits/8 || !(s.kind == 3 && s.bits == 32 || s.kind == 1 && (s.bits == 16 || s.bits == 24 || s.bits == 32)) {
		return nil
	}
	var flags uintptr
	if flow == 0 {
		flags = 0x20000
	}
	if !s.client.call(3, 0, flags, 5000000, 0, uintptr(unsafe.Pointer(ptr)), 0) || !s.client.call(14, uintptr(unsafe.Pointer(&capid)), uintptr(unsafe.Pointer(&s.reader))) || !s.client.call(10) {
		return nil
	}
	ok = true
	return s
}
func (s *input) poll() bool {
	for {
		var p *byte
		var n, flags uint32
		if !s.reader.call(3, uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&flags)), 0, 0) {
			return false
		}
		if n == 0 {
			return true
		}
		var buf []byte
		if flags&2 == 0 && p != nil {
			buf = unsafe.Slice(p, int(n)*s.stride)
		}
		for i := 0; i < int(n); i++ {
			var v float64
			if buf != nil {
				for c := 0; c < s.ch; c++ {
					b := buf[i*s.stride+c*s.bits/8:]
					switch s.bits {
					case 16:
						v += float64(int16(binary.LittleEndian.Uint16(b))) / 32768
					case 24:
						v += float64(int32(uint32(b[0])<<8|uint32(b[1])<<16|uint32(b[2])<<24)) / 2147483648
					case 32:
						t := binary.LittleEndian.Uint32(b)
						if s.kind == 3 {
							v += float64(math.Float32frombits(t))
						} else {
							v += float64(int32(t)) / 2147483648
						}
					}
				}
			}
			s.sum += v / float64(s.ch)
			s.samples++
			s.phase += 16000
			for s.phase >= s.rate {
				s.queue = append(s.queue, float32(s.sum/float64(s.samples)))
				s.phase -= s.rate
			}
			if s.phase < 16000 {
				s.sum = 0
				s.samples = 0
			}
		}
		if !s.reader.call(4, uintptr(n)) {
			return false
		}
	}
}

// Peak levels for the compact window. Keep no samples after the mix.
var peaks [2][14]int

func capture(w http.ResponseWriter, r *http.Request) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 0)
	if int32(hr) < 0 {
		w.WriteHeader(503)
		return
	}
	defer ole.NewProc("CoUninitialize").Call()
	var e *obj
	hr, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 23, uintptr(unsafe.Pointer(&enum)), uintptr(unsafe.Pointer(&e)))
	if int32(hr) < 0 {
		w.WriteHeader(503)
		return
	}
	defer e.drop()
	var settings audioOptions
    if readLocal("audio.json",&settings)!=nil{w.WriteHeader(500);return}
    probe:=r.URL.Query().Get("probe")=="1"
    if probe {settings.Device=r.Header.Get("X-Mic-ID")}
    micOnly:=probe || r.URL.Query().Get("mic")=="1"
    if micOnly && !probe && settings.Cues {
        syscall.NewLazyDLL("kernel32.dll").NewProc("Beep").Call(840,60)
        if r.Context().Err()!=nil{return}
    }
    mic := openInput(e, 1, settings.Device)
    if mic==nil && settings.Device!="" {http.Error(w,"microphone unavailable",409);return}
    if mic!=nil && micOnly && !probe && settings.Cues {
        defer syscall.NewLazyDLL("kernel32.dll").NewProc("Beep").Call(520,65)
    }
	defer mic.close()
	var sys *input
	if !micOnly {sys = openInput(e, 0,"")} else if mic == nil { w.WriteHeader(503); return }
	defer sys.close()
	if mic == nil && sys == nil {
		w.WriteHeader(503)
		return
	}
	mode := "both"
	if mic == nil {
		mode = "system"
	} else if sys == nil {
		mode = "mic"
	}
	w.Header().Set("X-Source", mode)
	w.Header().Set("Content-Type", "application/octet-stream")
	flush := w.(http.Flusher)
	flush.Flush()
	var timeout <-chan time.Time
    if probe {timeout=time.After(5*time.Second)}
    tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-timeout:return
        case <-tick.C:
			var mix [800]float32
			var level [2]int
			for channel, s := range []*input{mic, sys} {
				if s == nil {
					continue
				}
				if !s.poll() {
					return
				}
				n := min(len(s.queue), len(mix))
				for i, x := range s.queue[:n] {
					mix[i] += x
					level[channel] = max(level[channel], min(9, int(math.Sqrt(math.Abs(float64(x)))*16)))
				}
				s.queue = s.queue[n:]
			}
			stateLock.Lock()
			for c, v := range level {
				copy(peaks[c][:], peaks[c][1:])
				peaks[c][13] = v
			}
			stateLock.Unlock()
			var block [3200]byte
			for i, v := range mix {
				binary.LittleEndian.PutUint32(block[4*i:], math.Float32bits(max(float32(-1), min(float32(1), v))))
			}
			if _, err := w.Write(block[:]); err != nil {
				return
			}
			flush.Flush()
		}
	}
}
