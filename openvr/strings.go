package openvr

import (
	"bytes"
	"sync"
)

// maxOutString is the buffer size used for string results whose required
// length the API does not report (k_unMaxPropertyStringSize).
const maxOutString = int(MaxPropertyStringSize)

// outBufPool recycles the maxOutString sized buffers, so that string getters
// that are called every frame do not allocate 32 KiB each time.
var outBufPool = sync.Pool{New: func() any {
	b := make([]byte, maxOutString)
	return &b
}}

// getOutBuf returns a pooled buffer that reads as an empty string.
func getOutBuf() *[]byte {
	p := outBufPool.Get().(*[]byte)
	(*p)[0] = 0
	return p
}

func putOutBuf(p *[]byte) { outBufPool.Put(p) }

// outString runs the usual OpenVR "buffer + size, returns required size"
// protocol and returns the resulting string.
func outString(call func(buf *byte, size uint32) uint32) string {
	buf := make([]byte, 512)
	n := call(&buf[0], uint32(len(buf)))
	if int(n) > len(buf) {
		buf = make([]byte, n)
		call(&buf[0], uint32(len(buf)))
	}
	return bytesToString(buf)
}

// bytesToString converts a NUL terminated buffer to a string.
func bytesToString(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

// BytePtrFromString returns a pointer to a NUL terminated copy of s, for use
// with struct fields and parameters of C type "char *". The memory is owned
// by Go: keep the pointer reachable for as long as the runtime uses it.
func BytePtrFromString(s string) *byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return &b[0]
}

// CharsToString converts a fixed size "char [N]" struct member to a string.
func CharsToString(b []byte) string { return bytesToString(b) }
