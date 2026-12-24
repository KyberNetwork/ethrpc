package abi

import (
	"math/big"
	"strings"
	"testing"

	gethabi "github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/stretchr/testify/require"
)

// Callers decode one return against several ABI shapes and keep the first output that was filled, so a shape that
// fails half way must leave its output as it was.
func TestUnpackFailureLeavesOutputUntouched(t *testing.T) {
	parse := func(last string) gethabi.ABI {
		a, err := gethabi.JSON(strings.NewReader(`[{"type":"function","name":"slot0","inputs":[],"outputs":[
			{"name":"sqrtPriceX96","type":"uint160"},{"name":"tick","type":"int24"},{"name":"last","type":"` + last + `"}]}]`))
		require.NoError(t, err)
		return a
	}
	wide, narrow := parse("uint256"), parse("bool")
	data, err := wide.Methods["slot0"].Outputs.Pack(big.NewInt(7), big.NewInt(-5), big.NewInt(1000))
	require.NoError(t, err)

	var got struct {
		SqrtPriceX96, Tick *big.Int
		Last               bool
	}
	require.Error(t, UnpackIntoInterface(&narrow, &got, "slot0", data)) // 1000 is no bool
	require.Nil(t, got.SqrtPriceX96)
	require.Nil(t, got.Tick)
}

type embeddedResult struct {
	A *big.Int
	B uint8
}

// A single tuple output decodes into the struct behind an embedded pointer of an unexported type, as with geth.
func TestUnpackSingleTupleIntoEmbeddedUnexportedPointer(t *testing.T) {
	a, err := gethabi.JSON(strings.NewReader(`[{"type":"function","name":"get","inputs":[],"outputs":[
		{"name":"","type":"tuple","components":[{"name":"a","type":"uint256"},{"name":"b","type":"uint8"}]}]}]`))
	require.NoError(t, err)
	data := append(make([]byte, 31), 9)
	data = append(append(data, make([]byte, 31)...), 3)

	var want, got embeddedResult
	require.NoError(t, a.UnpackIntoInterface(&struct{ *embeddedResult }{&want}, "get", data))
	require.NoError(t, UnpackIntoInterface(&a, &struct{ *embeddedResult }{&got}, "get", data))
	require.Equal(t, want, got)
	require.EqualValues(t, 3, got.B)
}
