package main

/*
#cgo LDFLAGS: ${SRCDIR}/rust/target/release/libidentifier_rs.a -ldl -lm -lpthread
#include <stdint.h>
typedef struct { uint8_t problems, gender, scheme, from15; uint8_t normalized[18]; } Out;
void cn_check_batch(const uint8_t *input, const uint32_t *offsets, uint32_t n, uint32_t today, Out *out);
*/
import "C"

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"time"
	"unsafe"

	"github.com/tetratelabs/wazero"

	"github.com/ZhijieGears/identifier/gen"
)

// outSize is the size of the Rust Out struct: four bytes and the 18 normalized characters.
const outSize = 22

// Problem bits of the Rust library, in the contract's order.
var problemBits = []struct {
	bit  byte
	name gen.ValueProblem
}{{1, "empty"}, {2, "length"}, {4, "charset"}, {8, "checksum"}, {16, "birth_date"}, {32, "region_code"}}

func today() uint32 {
	y, m, d := time.Now().UTC().Date()
	return uint32(y*10000 + int(m)*100 + d)
}

// toResult builds the contract's result from one Out record.
func toResult(value string, o []byte) gen.PersonalIdResult {
	r := gen.PersonalIdResult{Value: value, Problems: []gen.ValueProblem{}}
	for _, b := range problemBits {
		if o[0]&b.bit != 0 {
			r.Problems = append(r.Problems, b.name)
		}
	}
	if o[0] != 0 {
		return r
	}
	n := string(o[4:22])
	r.Valid = true
	r.Normalized = gen.NewOptString(n)
	r.RegionCode = gen.NewOptString(n[:6])
	y := int(n[6]-'0')*1000 + int(n[7]-'0')*100 + int(n[8]-'0')*10 + int(n[9]-'0')
	m := int(n[10]-'0')*10 + int(n[11]-'0')
	d := int(n[12]-'0')*10 + int(n[13]-'0')
	r.BirthDate = gen.NewOptDate(time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC))
	if o[1] == 1 {
		r.Gender = gen.NewOptPersonalIdResultGender(gen.PersonalIdResultGenderMale)
	} else {
		r.Gender = gen.NewOptPersonalIdResultGender(gen.PersonalIdResultGenderFemale)
	}
	if o[2] == 2 {
		r.Scheme = gen.NewOptPersonalIdResultScheme(gen.PersonalIdResultSchemeCnResidencePermit)
	} else {
		r.Scheme = gen.NewOptPersonalIdResultScheme(gen.PersonalIdResultSchemeCnResidentID)
	}
	r.From15Digits = gen.NewOptBool(o[3] == 1)
	return r
}

// pack lays a batch out as the Rust function takes it: the values back to back and n+1 offsets.
func pack(values []string) ([]byte, []uint32) {
	offsets := make([]uint32, len(values)+1)
	size := 0
	for i, v := range values {
		size += len(v)
		offsets[i+1] = uint32(size)
	}
	input := make([]byte, 0, size+1)
	for _, v := range values {
		input = append(input, v...)
	}
	return input, offsets
}

// cgoCall calls the Rust static library linked into this program.
func cgoCall(_ context.Context, values []string) ([]gen.PersonalIdResult, error) {
	input, offsets := pack(values)
	if len(input) == 0 {
		input = []byte{0}
	}
	out := make([]C.Out, len(values))
	C.cn_check_batch((*C.uint8_t)(&input[0]), (*C.uint32_t)(&offsets[0]), C.uint32_t(len(values)), C.uint32_t(today()), &out[0])
	res := make([]gen.PersonalIdResult, len(values))
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&out[0])), len(out)*outSize)
	for i, v := range values {
		res[i] = toResult(v, raw[i*outSize:(i+1)*outSize])
	}
	return res, nil
}

// wasmCaller runs the Rust library compiled to WebAssembly in this process with wazero. Buffers are
// allocated once in the module's memory for the largest batch and reused.
func wasmCaller(path string, maxValues, maxBytes int) func(context.Context, []string) ([]gen.PersonalIdResult, error) {
	ctx := context.Background()
	code, err := os.ReadFile(path)
	if err != nil {
		fail(err)
	}
	rt := wazero.NewRuntime(ctx)
	mod, err := rt.Instantiate(ctx, code)
	if err != nil {
		fail(err)
	}
	alloc, check, mem := mod.ExportedFunction("alloc"), mod.ExportedFunction("cn_check_batch"), mod.Memory()
	buf := func(size int) uint32 {
		r, err := alloc.Call(ctx, uint64(size))
		if err != nil {
			fail(err)
		}
		return uint32(r[0])
	}
	inPtr, offPtr, outPtr := buf(maxBytes), buf(4*(maxValues+1)), buf(outSize*maxValues)
	stack := make([]uint64, 5)
	return func(ctx context.Context, values []string) ([]gen.PersonalIdResult, error) {
		input, offsets := pack(values)
		if len(input) > maxBytes || len(values) > maxValues {
			return nil, fmt.Errorf("batch larger than the wasm buffers")
		}
		mem.Write(inPtr, input)
		off := make([]byte, 4*len(offsets))
		for i, o := range offsets {
			binary.LittleEndian.PutUint32(off[4*i:], o)
		}
		mem.Write(offPtr, off)
		stack[0], stack[1], stack[2], stack[3], stack[4] = uint64(inPtr), uint64(offPtr), uint64(len(values)), uint64(today()), uint64(outPtr)
		if err := check.CallWithStack(ctx, stack); err != nil {
			return nil, err
		}
		raw, ok := mem.Read(outPtr, uint32(outSize*len(values)))
		if !ok {
			return nil, fmt.Errorf("wasm result out of range")
		}
		res := make([]gen.PersonalIdResult, len(values))
		for i, v := range values {
			res[i] = toResult(v, raw[i*outSize:(i+1)*outSize])
		}
		return res, nil
	}
}
