// Automatically generated marshal implementation. See tools/go_marshal.

package ext4

import (
	"github.com/kuasar-sandbox/gvisor/pkg/gohacks"
	"github.com/kuasar-sandbox/gvisor/pkg/hostarch"
	"github.com/kuasar-sandbox/gvisor/pkg/marshal"
	"io"
	"runtime"
	"unsafe"
)

// Marshallable types used by this file.
var _ marshal.Marshallable = (*DXCountLimit)(nil)
var _ marshal.Marshallable = (*DXEntry)(nil)
var _ marshal.Marshallable = (*DXRootInfo)(nil)
var _ marshal.Marshallable = (*DXTail)(nil)
var _ marshal.Marshallable = (*DirEntryHeader)(nil)
var _ marshal.Marshallable = (*DirEntryTail)(nil)
var _ marshal.Marshallable = (*ExtentHeader)(nil)
var _ marshal.Marshallable = (*ExtentIdx)(nil)
var _ marshal.Marshallable = (*ExtentLeaf)(nil)
var _ marshal.Marshallable = (*ExtentTail)(nil)
var _ marshal.Marshallable = (*GroupDesc32)(nil)
var _ marshal.Marshallable = (*GroupDesc64Ext)(nil)
var _ marshal.Marshallable = (*InodeBase)(nil)
var _ marshal.Marshallable = (*InodeExtra)(nil)
var _ marshal.Marshallable = (*SuperBlock)(nil)
var _ marshal.Marshallable = (*XattrEntry)(nil)
var _ marshal.Marshallable = (*XattrHeader)(nil)

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (d *DirEntryHeader) SizeBytes() int {
	return 8
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (d *DirEntryHeader) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(d.Inode))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(d.RecLen))
	dst = dst[2:]
	dst[0] = byte(d.NameLen)
	dst = dst[1:]
	dst[0] = byte(d.FileType)
	dst = dst[1:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (d *DirEntryHeader) UnmarshalBytes(src []byte) []byte {
	d.Inode = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	d.RecLen = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	d.NameLen = uint8(src[0])
	src = src[1:]
	d.FileType = uint8(src[0])
	src = src[1:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (d *DirEntryHeader) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (d *DirEntryHeader) MarshalUnsafe(dst []byte) []byte {
	size := d.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(d), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (d *DirEntryHeader) UnmarshalUnsafe(src []byte) []byte {
	size := d.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(d), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (d *DirEntryHeader) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (d *DirEntryHeader) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return d.CopyOutN(cc, addr, d.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (d *DirEntryHeader) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (d *DirEntryHeader) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return d.CopyInN(cc, addr, d.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (d *DirEntryHeader) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (d *DirEntryTail) SizeBytes() int {
	return 12
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (d *DirEntryTail) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(d.ReservedZero1))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(d.RecLen))
	dst = dst[2:]
	dst[0] = byte(d.ReservedZero2)
	dst = dst[1:]
	dst[0] = byte(d.ReservedFT)
	dst = dst[1:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(d.Checksum))
	dst = dst[4:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (d *DirEntryTail) UnmarshalBytes(src []byte) []byte {
	d.ReservedZero1 = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	d.RecLen = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	d.ReservedZero2 = uint8(src[0])
	src = src[1:]
	d.ReservedFT = uint8(src[0])
	src = src[1:]
	d.Checksum = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (d *DirEntryTail) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (d *DirEntryTail) MarshalUnsafe(dst []byte) []byte {
	size := d.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(d), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (d *DirEntryTail) UnmarshalUnsafe(src []byte) []byte {
	size := d.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(d), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (d *DirEntryTail) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (d *DirEntryTail) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return d.CopyOutN(cc, addr, d.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (d *DirEntryTail) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (d *DirEntryTail) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return d.CopyInN(cc, addr, d.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (d *DirEntryTail) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (e *ExtentHeader) SizeBytes() int {
	return 12
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (e *ExtentHeader) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(e.Magic))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(e.Entries))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(e.Max))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(e.Depth))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(e.Generation))
	dst = dst[4:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (e *ExtentHeader) UnmarshalBytes(src []byte) []byte {
	e.Magic = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	e.Entries = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	e.Max = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	e.Depth = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	e.Generation = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (e *ExtentHeader) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (e *ExtentHeader) MarshalUnsafe(dst []byte) []byte {
	size := e.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(e), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (e *ExtentHeader) UnmarshalUnsafe(src []byte) []byte {
	size := e.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(e), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (e *ExtentHeader) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(e))), e.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that e
	// must live until the use above.
	runtime.KeepAlive(e) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (e *ExtentHeader) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return e.CopyOutN(cc, addr, e.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (e *ExtentHeader) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(e))), e.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that e
	// must live until the use above.
	runtime.KeepAlive(e) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (e *ExtentHeader) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return e.CopyInN(cc, addr, e.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (e *ExtentHeader) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(e))), e.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that e
	// must live until the use above.
	runtime.KeepAlive(e) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (e *ExtentIdx) SizeBytes() int {
	return 12
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (e *ExtentIdx) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(e.Block))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(e.LeafLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(e.LeafHi))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(e.Unused))
	dst = dst[2:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (e *ExtentIdx) UnmarshalBytes(src []byte) []byte {
	e.Block = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	e.LeafLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	e.LeafHi = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	e.Unused = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (e *ExtentIdx) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (e *ExtentIdx) MarshalUnsafe(dst []byte) []byte {
	size := e.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(e), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (e *ExtentIdx) UnmarshalUnsafe(src []byte) []byte {
	size := e.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(e), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (e *ExtentIdx) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(e))), e.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that e
	// must live until the use above.
	runtime.KeepAlive(e) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (e *ExtentIdx) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return e.CopyOutN(cc, addr, e.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (e *ExtentIdx) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(e))), e.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that e
	// must live until the use above.
	runtime.KeepAlive(e) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (e *ExtentIdx) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return e.CopyInN(cc, addr, e.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (e *ExtentIdx) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(e))), e.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that e
	// must live until the use above.
	runtime.KeepAlive(e) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (e *ExtentLeaf) SizeBytes() int {
	return 12
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (e *ExtentLeaf) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(e.Block))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(e.Len))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(e.StartHi))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(e.StartLo))
	dst = dst[4:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (e *ExtentLeaf) UnmarshalBytes(src []byte) []byte {
	e.Block = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	e.Len = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	e.StartHi = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	e.StartLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (e *ExtentLeaf) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (e *ExtentLeaf) MarshalUnsafe(dst []byte) []byte {
	size := e.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(e), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (e *ExtentLeaf) UnmarshalUnsafe(src []byte) []byte {
	size := e.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(e), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (e *ExtentLeaf) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(e))), e.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that e
	// must live until the use above.
	runtime.KeepAlive(e) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (e *ExtentLeaf) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return e.CopyOutN(cc, addr, e.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (e *ExtentLeaf) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(e))), e.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that e
	// must live until the use above.
	runtime.KeepAlive(e) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (e *ExtentLeaf) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return e.CopyInN(cc, addr, e.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (e *ExtentLeaf) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(e))), e.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that e
	// must live until the use above.
	runtime.KeepAlive(e) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (e *ExtentTail) SizeBytes() int {
	return 4
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (e *ExtentTail) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(e.Checksum))
	dst = dst[4:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (e *ExtentTail) UnmarshalBytes(src []byte) []byte {
	e.Checksum = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (e *ExtentTail) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (e *ExtentTail) MarshalUnsafe(dst []byte) []byte {
	size := e.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(e), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (e *ExtentTail) UnmarshalUnsafe(src []byte) []byte {
	size := e.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(e), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (e *ExtentTail) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(e))), e.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that e
	// must live until the use above.
	runtime.KeepAlive(e) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (e *ExtentTail) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return e.CopyOutN(cc, addr, e.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (e *ExtentTail) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(e))), e.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that e
	// must live until the use above.
	runtime.KeepAlive(e) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (e *ExtentTail) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return e.CopyInN(cc, addr, e.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (e *ExtentTail) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(e))), e.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that e
	// must live until the use above.
	runtime.KeepAlive(e) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (g *GroupDesc32) SizeBytes() int {
	return 32
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (g *GroupDesc32) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(g.BlockBitmapLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(g.InodeBitmapLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(g.InodeTableLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.FreeBlocksCountLo))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.FreeInodesCountLo))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.UsedDirsCountLo))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.Flags))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(g.ExcludeBitmapLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.BlockBitmapCsumLo))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.InodeBitmapCsumLo))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.ItableUnusedLo))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.Checksum))
	dst = dst[2:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (g *GroupDesc32) UnmarshalBytes(src []byte) []byte {
	g.BlockBitmapLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	g.InodeBitmapLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	g.InodeTableLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	g.FreeBlocksCountLo = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	g.FreeInodesCountLo = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	g.UsedDirsCountLo = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	g.Flags = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	g.ExcludeBitmapLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	g.BlockBitmapCsumLo = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	g.InodeBitmapCsumLo = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	g.ItableUnusedLo = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	g.Checksum = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (g *GroupDesc32) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (g *GroupDesc32) MarshalUnsafe(dst []byte) []byte {
	size := g.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(g), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (g *GroupDesc32) UnmarshalUnsafe(src []byte) []byte {
	size := g.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(g), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (g *GroupDesc32) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(g))), g.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that g
	// must live until the use above.
	runtime.KeepAlive(g) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (g *GroupDesc32) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return g.CopyOutN(cc, addr, g.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (g *GroupDesc32) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(g))), g.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that g
	// must live until the use above.
	runtime.KeepAlive(g) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (g *GroupDesc32) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return g.CopyInN(cc, addr, g.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (g *GroupDesc32) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(g))), g.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that g
	// must live until the use above.
	runtime.KeepAlive(g) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (g *GroupDesc64Ext) SizeBytes() int {
	return 32
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (g *GroupDesc64Ext) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(g.BlockBitmapHi))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(g.InodeBitmapHi))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(g.InodeTableHi))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.FreeBlocksCountHi))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.FreeInodesCountHi))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.UsedDirsCountHi))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.ItableUnusedHi))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(g.ExcludeBitmapHi))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.BlockBitmapCsumHi))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(g.InodeBitmapCsumHi))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(g.Reserved))
	dst = dst[4:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (g *GroupDesc64Ext) UnmarshalBytes(src []byte) []byte {
	g.BlockBitmapHi = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	g.InodeBitmapHi = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	g.InodeTableHi = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	g.FreeBlocksCountHi = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	g.FreeInodesCountHi = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	g.UsedDirsCountHi = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	g.ItableUnusedHi = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	g.ExcludeBitmapHi = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	g.BlockBitmapCsumHi = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	g.InodeBitmapCsumHi = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	g.Reserved = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (g *GroupDesc64Ext) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (g *GroupDesc64Ext) MarshalUnsafe(dst []byte) []byte {
	size := g.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(g), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (g *GroupDesc64Ext) UnmarshalUnsafe(src []byte) []byte {
	size := g.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(g), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (g *GroupDesc64Ext) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(g))), g.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that g
	// must live until the use above.
	runtime.KeepAlive(g) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (g *GroupDesc64Ext) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return g.CopyOutN(cc, addr, g.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (g *GroupDesc64Ext) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(g))), g.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that g
	// must live until the use above.
	runtime.KeepAlive(g) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (g *GroupDesc64Ext) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return g.CopyInN(cc, addr, g.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (g *GroupDesc64Ext) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(g))), g.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that g
	// must live until the use above.
	runtime.KeepAlive(g) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (i *InodeBase) SizeBytes() int {
	return 68 +
		1*60
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (i *InodeBase) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(i.Mode))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(i.UIDLo))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.SizeLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.AtimeLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.CtimeLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.MtimeLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.Dtime))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(i.GIDLo))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(i.LinksCount))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.BlocksLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.Flags))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.OSD1))
	dst = dst[4:]
	for idx := 0; idx < 60; idx++ {
		dst[0] = byte(i.Block[idx])
		dst = dst[1:]
	}
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.Generation))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.FileACLLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.SizeHi))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.ObsoFaddr))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(i.BlocksHi))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(i.FileACLHi))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(i.UIDHi))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(i.GIDHi))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(i.ChecksumLo))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(i.Reserved))
	dst = dst[2:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (i *InodeBase) UnmarshalBytes(src []byte) []byte {
	i.Mode = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	i.UIDLo = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	i.SizeLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.AtimeLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.CtimeLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.MtimeLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.Dtime = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.GIDLo = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	i.LinksCount = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	i.BlocksLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.Flags = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.OSD1 = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	for idx := 0; idx < 60; idx++ {
		i.Block[idx] = src[0]
		src = src[1:]
	}
	i.Generation = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.FileACLLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.SizeHi = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.ObsoFaddr = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.BlocksHi = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	i.FileACLHi = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	i.UIDHi = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	i.GIDHi = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	i.ChecksumLo = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	i.Reserved = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (i *InodeBase) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (i *InodeBase) MarshalUnsafe(dst []byte) []byte {
	size := i.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(i), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (i *InodeBase) UnmarshalUnsafe(src []byte) []byte {
	size := i.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(i), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (i *InodeBase) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(i))), i.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that i
	// must live until the use above.
	runtime.KeepAlive(i) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (i *InodeBase) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return i.CopyOutN(cc, addr, i.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (i *InodeBase) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(i))), i.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that i
	// must live until the use above.
	runtime.KeepAlive(i) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (i *InodeBase) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return i.CopyInN(cc, addr, i.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (i *InodeBase) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(i))), i.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that i
	// must live until the use above.
	runtime.KeepAlive(i) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (i *InodeExtra) SizeBytes() int {
	return 24
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (i *InodeExtra) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(i.ExtraISize))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(i.ChecksumHi))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.CtimeExtra))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.MtimeExtra))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.AtimeExtra))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.CrtimeLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(i.CrtimeExtra))
	dst = dst[4:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (i *InodeExtra) UnmarshalBytes(src []byte) []byte {
	i.ExtraISize = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	i.ChecksumHi = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	i.CtimeExtra = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.MtimeExtra = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.AtimeExtra = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.CrtimeLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	i.CrtimeExtra = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (i *InodeExtra) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (i *InodeExtra) MarshalUnsafe(dst []byte) []byte {
	size := i.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(i), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (i *InodeExtra) UnmarshalUnsafe(src []byte) []byte {
	size := i.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(i), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (i *InodeExtra) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(i))), i.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that i
	// must live until the use above.
	runtime.KeepAlive(i) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (i *InodeExtra) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return i.CopyOutN(cc, addr, i.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (i *InodeExtra) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(i))), i.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that i
	// must live until the use above.
	runtime.KeepAlive(i) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (i *InodeExtra) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return i.CopyInN(cc, addr, i.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (i *InodeExtra) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(i))), i.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that i
	// must live until the use above.
	runtime.KeepAlive(i) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (s *SuperBlock) SizeBytes() int {
	return 196 +
		1*16 +
		1*16 +
		1*64 +
		1*16 +
		4*4 +
		4*17 +
		1*240 +
		1*392
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (s *SuperBlock) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.InodesCount))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.BlocksCountLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.RBlocksCountLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.FreeBlocksCountLo))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.FreeInodesCount))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.FirstDataBlock))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.LogBlockSize))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.LogClusterSize))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.BlocksPerGroup))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.ClustersPerGroup))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.InodesPerGroup))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.MTime))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.WTime))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.MntCount))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.MaxMntCount))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.Magic))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.State))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.Errors))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.MinorRevLevel))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.LastCheck))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.CheckInterval))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.CreatorOS))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.RevLevel))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.DefResUID))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.DefResGID))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.FirstIno))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.InodeSize))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.BlockGroupNr))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.FeatureCompat))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.FeatureIncompat))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.FeatureROCompat))
	dst = dst[4:]
	for idx := 0; idx < 16; idx++ {
		dst[0] = byte(s.UUID[idx])
		dst = dst[1:]
	}
	for idx := 0; idx < 16; idx++ {
		dst[0] = byte(s.VolumeName[idx])
		dst = dst[1:]
	}
	for idx := 0; idx < 64; idx++ {
		dst[0] = byte(s.LastMounted[idx])
		dst = dst[1:]
	}
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.AlgorithmUsageBitmap))
	dst = dst[4:]
	dst[0] = byte(s.PreallocBlocks)
	dst = dst[1:]
	dst[0] = byte(s.PreallocDirBlocks)
	dst = dst[1:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.ReservedGDTBlocks))
	dst = dst[2:]
	for idx := 0; idx < 16; idx++ {
		dst[0] = byte(s.JournalUUID[idx])
		dst = dst[1:]
	}
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.JournalInum))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.JournalDev))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.LastOrphan))
	dst = dst[4:]
	for idx := 0; idx < 4; idx++ {
		hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.HashSeed[idx]))
		dst = dst[4:]
	}
	dst[0] = byte(s.DefHashVersion)
	dst = dst[1:]
	dst[0] = byte(s.JnlBackupType)
	dst = dst[1:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.DescSize))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.DefaultMountOpts))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.FirstMetaBG))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.MkfsTime))
	dst = dst[4:]
	for idx := 0; idx < 17; idx++ {
		hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.JnlBlocks[idx]))
		dst = dst[4:]
	}
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.BlocksCountHi))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.RBlocksCountHi))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.FreeBlocksCountHi))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.MinExtraISize))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.WantExtraISize))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.Flags))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.RaidStride))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(s.MMPUpdateInterval))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint64(dst[:8], uint64(s.MMPBlock))
	dst = dst[8:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.RaidStripeWidth))
	dst = dst[4:]
	dst[0] = byte(s.LogGroupsPerFlex)
	dst = dst[1:]
	dst[0] = byte(s.ChecksumType)
	dst = dst[1:]
	dst[0] = byte(s.EncryptionLevel)
	dst = dst[1:]
	dst[0] = byte(s.ReservedPad)
	dst = dst[1:]
	hostarch.ByteOrder.PutUint64(dst[:8], uint64(s.KbytesWritten))
	dst = dst[8:]
	for idx := 0; idx < 240; idx++ {
		dst[0] = byte(s.Reserved1[idx])
		dst = dst[1:]
	}
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.ChecksumSeed))
	dst = dst[4:]
	for idx := 0; idx < 392; idx++ {
		dst[0] = byte(s.Reserved2[idx])
		dst = dst[1:]
	}
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(s.Checksum))
	dst = dst[4:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (s *SuperBlock) UnmarshalBytes(src []byte) []byte {
	s.InodesCount = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.BlocksCountLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.RBlocksCountLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.FreeBlocksCountLo = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.FreeInodesCount = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.FirstDataBlock = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.LogBlockSize = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.LogClusterSize = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.BlocksPerGroup = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.ClustersPerGroup = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.InodesPerGroup = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.MTime = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.WTime = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.MntCount = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.MaxMntCount = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.Magic = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.State = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.Errors = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.MinorRevLevel = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.LastCheck = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.CheckInterval = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.CreatorOS = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.RevLevel = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.DefResUID = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.DefResGID = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.FirstIno = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.InodeSize = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.BlockGroupNr = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.FeatureCompat = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.FeatureIncompat = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.FeatureROCompat = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	for idx := 0; idx < 16; idx++ {
		s.UUID[idx] = src[0]
		src = src[1:]
	}
	for idx := 0; idx < 16; idx++ {
		s.VolumeName[idx] = src[0]
		src = src[1:]
	}
	for idx := 0; idx < 64; idx++ {
		s.LastMounted[idx] = src[0]
		src = src[1:]
	}
	s.AlgorithmUsageBitmap = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.PreallocBlocks = uint8(src[0])
	src = src[1:]
	s.PreallocDirBlocks = uint8(src[0])
	src = src[1:]
	s.ReservedGDTBlocks = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	for idx := 0; idx < 16; idx++ {
		s.JournalUUID[idx] = src[0]
		src = src[1:]
	}
	s.JournalInum = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.JournalDev = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.LastOrphan = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	for idx := 0; idx < 4; idx++ {
		s.HashSeed[idx] = uint32(hostarch.ByteOrder.Uint32(src[:4]))
		src = src[4:]
	}
	s.DefHashVersion = uint8(src[0])
	src = src[1:]
	s.JnlBackupType = uint8(src[0])
	src = src[1:]
	s.DescSize = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.DefaultMountOpts = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.FirstMetaBG = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.MkfsTime = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	for idx := 0; idx < 17; idx++ {
		s.JnlBlocks[idx] = uint32(hostarch.ByteOrder.Uint32(src[:4]))
		src = src[4:]
	}
	s.BlocksCountHi = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.RBlocksCountHi = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.FreeBlocksCountHi = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.MinExtraISize = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.WantExtraISize = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.Flags = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.RaidStride = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.MMPUpdateInterval = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	s.MMPBlock = uint64(hostarch.ByteOrder.Uint64(src[:8]))
	src = src[8:]
	s.RaidStripeWidth = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	s.LogGroupsPerFlex = uint8(src[0])
	src = src[1:]
	s.ChecksumType = uint8(src[0])
	src = src[1:]
	s.EncryptionLevel = uint8(src[0])
	src = src[1:]
	s.ReservedPad = uint8(src[0])
	src = src[1:]
	s.KbytesWritten = uint64(hostarch.ByteOrder.Uint64(src[:8]))
	src = src[8:]
	for idx := 0; idx < 240; idx++ {
		s.Reserved1[idx] = src[0]
		src = src[1:]
	}
	s.ChecksumSeed = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	for idx := 0; idx < 392; idx++ {
		s.Reserved2[idx] = src[0]
		src = src[1:]
	}
	s.Checksum = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (s *SuperBlock) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (s *SuperBlock) MarshalUnsafe(dst []byte) []byte {
	size := s.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(s), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (s *SuperBlock) UnmarshalUnsafe(src []byte) []byte {
	size := s.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(s), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (s *SuperBlock) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(s))), s.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that s
	// must live until the use above.
	runtime.KeepAlive(s) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (s *SuperBlock) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return s.CopyOutN(cc, addr, s.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (s *SuperBlock) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(s))), s.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that s
	// must live until the use above.
	runtime.KeepAlive(s) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (s *SuperBlock) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return s.CopyInN(cc, addr, s.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (s *SuperBlock) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(s))), s.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that s
	// must live until the use above.
	runtime.KeepAlive(s) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (d *DXCountLimit) SizeBytes() int {
	return 4
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (d *DXCountLimit) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(d.Limit))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(d.Count))
	dst = dst[2:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (d *DXCountLimit) UnmarshalBytes(src []byte) []byte {
	d.Limit = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	d.Count = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (d *DXCountLimit) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (d *DXCountLimit) MarshalUnsafe(dst []byte) []byte {
	size := d.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(d), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (d *DXCountLimit) UnmarshalUnsafe(src []byte) []byte {
	size := d.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(d), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (d *DXCountLimit) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (d *DXCountLimit) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return d.CopyOutN(cc, addr, d.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (d *DXCountLimit) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (d *DXCountLimit) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return d.CopyInN(cc, addr, d.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (d *DXCountLimit) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (d *DXEntry) SizeBytes() int {
	return 8
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (d *DXEntry) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(d.Hash))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(d.Block))
	dst = dst[4:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (d *DXEntry) UnmarshalBytes(src []byte) []byte {
	d.Hash = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	d.Block = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (d *DXEntry) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (d *DXEntry) MarshalUnsafe(dst []byte) []byte {
	size := d.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(d), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (d *DXEntry) UnmarshalUnsafe(src []byte) []byte {
	size := d.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(d), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (d *DXEntry) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (d *DXEntry) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return d.CopyOutN(cc, addr, d.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (d *DXEntry) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (d *DXEntry) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return d.CopyInN(cc, addr, d.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (d *DXEntry) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (d *DXRootInfo) SizeBytes() int {
	return 8
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (d *DXRootInfo) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(d.ReservedZero))
	dst = dst[4:]
	dst[0] = byte(d.HashVersion)
	dst = dst[1:]
	dst[0] = byte(d.InfoLength)
	dst = dst[1:]
	dst[0] = byte(d.IndirectLevels)
	dst = dst[1:]
	dst[0] = byte(d.UnusedFlags)
	dst = dst[1:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (d *DXRootInfo) UnmarshalBytes(src []byte) []byte {
	d.ReservedZero = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	d.HashVersion = uint8(src[0])
	src = src[1:]
	d.InfoLength = uint8(src[0])
	src = src[1:]
	d.IndirectLevels = uint8(src[0])
	src = src[1:]
	d.UnusedFlags = uint8(src[0])
	src = src[1:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (d *DXRootInfo) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (d *DXRootInfo) MarshalUnsafe(dst []byte) []byte {
	size := d.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(d), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (d *DXRootInfo) UnmarshalUnsafe(src []byte) []byte {
	size := d.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(d), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (d *DXRootInfo) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (d *DXRootInfo) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return d.CopyOutN(cc, addr, d.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (d *DXRootInfo) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (d *DXRootInfo) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return d.CopyInN(cc, addr, d.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (d *DXRootInfo) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (d *DXTail) SizeBytes() int {
	return 8
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (d *DXTail) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(d.Reserved))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(d.Checksum))
	dst = dst[4:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (d *DXTail) UnmarshalBytes(src []byte) []byte {
	d.Reserved = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	d.Checksum = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (d *DXTail) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (d *DXTail) MarshalUnsafe(dst []byte) []byte {
	size := d.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(d), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (d *DXTail) UnmarshalUnsafe(src []byte) []byte {
	size := d.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(d), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (d *DXTail) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (d *DXTail) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return d.CopyOutN(cc, addr, d.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (d *DXTail) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (d *DXTail) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return d.CopyInN(cc, addr, d.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (d *DXTail) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(d))), d.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that d
	// must live until the use above.
	runtime.KeepAlive(d) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (x *XattrEntry) SizeBytes() int {
	return 16
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (x *XattrEntry) MarshalBytes(dst []byte) []byte {
	dst[0] = byte(x.NameLen)
	dst = dst[1:]
	dst[0] = byte(x.NameIndex)
	dst = dst[1:]
	hostarch.ByteOrder.PutUint16(dst[:2], uint16(x.ValueOffs))
	dst = dst[2:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(x.ValueInum))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(x.ValueSize))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(x.Hash))
	dst = dst[4:]
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (x *XattrEntry) UnmarshalBytes(src []byte) []byte {
	x.NameLen = uint8(src[0])
	src = src[1:]
	x.NameIndex = uint8(src[0])
	src = src[1:]
	x.ValueOffs = uint16(hostarch.ByteOrder.Uint16(src[:2]))
	src = src[2:]
	x.ValueInum = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	x.ValueSize = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	x.Hash = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (x *XattrEntry) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (x *XattrEntry) MarshalUnsafe(dst []byte) []byte {
	size := x.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(x), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (x *XattrEntry) UnmarshalUnsafe(src []byte) []byte {
	size := x.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(x), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (x *XattrEntry) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(x))), x.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that x
	// must live until the use above.
	runtime.KeepAlive(x) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (x *XattrEntry) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return x.CopyOutN(cc, addr, x.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (x *XattrEntry) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(x))), x.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that x
	// must live until the use above.
	runtime.KeepAlive(x) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (x *XattrEntry) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return x.CopyInN(cc, addr, x.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (x *XattrEntry) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(x))), x.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that x
	// must live until the use above.
	runtime.KeepAlive(x) // escapes: replaced by intrinsic.
	return int64(length), err
}

// SizeBytes implements marshal.Marshallable.SizeBytes.
func (x *XattrHeader) SizeBytes() int {
	return 20 +
		4*3
}

// MarshalBytes implements marshal.Marshallable.MarshalBytes.
func (x *XattrHeader) MarshalBytes(dst []byte) []byte {
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(x.Magic))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(x.Refcount))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(x.Blocks))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(x.Hash))
	dst = dst[4:]
	hostarch.ByteOrder.PutUint32(dst[:4], uint32(x.Checksum))
	dst = dst[4:]
	for idx := 0; idx < 3; idx++ {
		hostarch.ByteOrder.PutUint32(dst[:4], uint32(x.Reserved[idx]))
		dst = dst[4:]
	}
	return dst
}

// UnmarshalBytes implements marshal.Marshallable.UnmarshalBytes.
func (x *XattrHeader) UnmarshalBytes(src []byte) []byte {
	x.Magic = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	x.Refcount = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	x.Blocks = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	x.Hash = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	x.Checksum = uint32(hostarch.ByteOrder.Uint32(src[:4]))
	src = src[4:]
	for idx := 0; idx < 3; idx++ {
		x.Reserved[idx] = uint32(hostarch.ByteOrder.Uint32(src[:4]))
		src = src[4:]
	}
	return src
}

// Packed implements marshal.Marshallable.Packed.
//
//go:nosplit
func (x *XattrHeader) Packed() bool {
	return true
}

// MarshalUnsafe implements marshal.Marshallable.MarshalUnsafe.
func (x *XattrHeader) MarshalUnsafe(dst []byte) []byte {
	size := x.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(&dst[0]), unsafe.Pointer(x), uintptr(size))
	return dst[size:]
}

// UnmarshalUnsafe implements marshal.Marshallable.UnmarshalUnsafe.
func (x *XattrHeader) UnmarshalUnsafe(src []byte) []byte {
	size := x.SizeBytes()
	gohacks.Memmove(unsafe.Pointer(x), unsafe.Pointer(&src[0]), uintptr(size))
	return src[size:]
}

// CopyOutN implements marshal.Marshallable.CopyOutN.
func (x *XattrHeader) CopyOutN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(x))), x.SizeBytes())

	length, err := cc.CopyOutBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that x
	// must live until the use above.
	runtime.KeepAlive(x) // escapes: replaced by intrinsic.
	return length, err
}

// CopyOut implements marshal.Marshallable.CopyOut.
func (x *XattrHeader) CopyOut(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return x.CopyOutN(cc, addr, x.SizeBytes())
}

// CopyInN implements marshal.Marshallable.CopyInN.
func (x *XattrHeader) CopyInN(cc marshal.CopyContext, addr hostarch.Addr, limit int) (int, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(x))), x.SizeBytes())

	length, err := cc.CopyInBytes(addr, buf[:limit]) // escapes: okay.
	// Since we bypassed the compiler's escape analysis, indicate that x
	// must live until the use above.
	runtime.KeepAlive(x) // escapes: replaced by intrinsic.
	return length, err
}

// CopyIn implements marshal.Marshallable.CopyIn.
func (x *XattrHeader) CopyIn(cc marshal.CopyContext, addr hostarch.Addr) (int, error) {
	return x.CopyInN(cc, addr, x.SizeBytes())
}

// WriteTo implements io.WriterTo.WriteTo.
func (x *XattrHeader) WriteTo(writer io.Writer) (int64, error) {
	buf := unsafe.Slice((*byte)(gohacks.Noescape(unsafe.Pointer(x))), x.SizeBytes())

	length, err := writer.Write(buf)
	// Since we bypassed the compiler's escape analysis, indicate that x
	// must live until the use above.
	runtime.KeepAlive(x) // escapes: replaced by intrinsic.
	return int64(length), err
}
