package vre

/*
#cgo LDFLAGS: -L${SRCDIR}/../../vre/target/release -lvre
#cgo CFLAGS: -I${SRCDIR}/../../vre/include

#include "vre.h"
#include <stdlib.h>
*/
import "C"
import (
	"errors"
	"runtime"
	"unsafe"
)

var (
	ErrNullPointer  = errors.New("null pointer")
	ErrInvalidInput = errors.New("invalid input")
	ErrAllocation   = errors.New("allocation failed")
	ErrInternal     = errors.New("internal error")
)

type Context struct {
	ptr *C.vre_context_t
}

func Init(hmacSecret string) (*Context, error) {
	cSecret := C.CString(hmacSecret)
	defer C.free(unsafe.Pointer(cSecret))

	var ctx *C.vre_context_t
	ret := C.vre_init(cSecret, &ctx)
	if ret != C.VRE_OK {
		return nil, mapError(ret)
	}
	c := &Context{ptr: ctx}
	runtime.SetFinalizer(c, (*Context).Close)
	return c, nil
}

func (c *Context) Close() {
	if c.ptr != nil {
		C.vre_free(c.ptr)
		c.ptr = nil
	}
}

func (c *Context) Tokenize(input string) ([]uint32, error) {
	cInput := C.CString(input)
	defer C.free(unsafe.Pointer(cInput))

	var tokens C.vre_tokens_t
	ret := C.vre_tokenize(c.ptr, cInput, C.size_t(len(input)), &tokens)
	if ret != C.VRE_OK {
		return nil, mapError(ret)
	}
	defer C.vre_tokens_free(&tokens)

	count := int(tokens.count)
	if count == 0 {
		return []uint32{}, nil
	}
	slice := unsafe.Slice((*uint32)(tokens.tokens), count)
	result := make([]uint32, count)
	copy(result, slice)
	return result, nil
}

func (c *Context) Normalize(input string) (string, error) {
	cInput := C.CString(input)
	defer C.free(unsafe.Pointer(cInput))

	var out *C.char
	var outLen C.size_t
	ret := C.vre_normalize(c.ptr, cInput, C.size_t(len(input)), &out, &outLen)
	if ret != C.VRE_OK {
		return "", mapError(ret)
	}
	defer C.vre_string_free(out)

	return C.GoStringN(out, C.int(outLen)), nil
}

func (c *Context) CacheKey(input string) (string, error) {
	cInput := C.CString(input)
	defer C.free(unsafe.Pointer(cInput))

	var key C.vre_cache_key_t
	ret := C.vre_cache_key(c.ptr, cInput, C.size_t(len(input)), &key)
	if ret != C.VRE_OK {
		return "", mapError(ret)
	}
	defer C.vre_cache_key_free(&key)

	return C.GoStringN(key.key, C.int(key.len)), nil
}

func (c *Context) Qminsky(input string, nLevels uint32) (k, m uint32, err error) {
	cInput := C.CString(input)
	defer C.free(unsafe.Pointer(cInput))

	var qm C.vre_qminsky_t
	ret := C.vre_qminsky(c.ptr, cInput, C.size_t(len(input)), C.uint(nLevels), &qm)
	if ret != C.VRE_OK {
		return 0, 0, mapError(ret)
	}
	return uint32(qm.k), uint32(qm.m), nil
}

func mapError(code C.int) error {
	switch code {
	case C.VRE_ERR_NULL_POINTER:
		return ErrNullPointer
	case C.VRE_ERR_INVALID_INPUT:
		return ErrInvalidInput
	case C.VRE_ERR_ALLOCATION:
		return ErrAllocation
	case C.VRE_ERR_INTERNAL:
		return ErrInternal
	default:
		return ErrInternal
	}
}