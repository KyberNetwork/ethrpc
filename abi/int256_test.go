package abi

import (
	"math/big"
	"strings"
	"testing"

	"github.com/KyberNetwork/int256"
	gethabi "github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/stretchr/testify/require"
)

func TestInt256(t *testing.T) {
	a, err := gethabi.JSON(strings.NewReader(`[{"type":"function","name":"f",
		"inputs":[{"name":"net","type":"int128"},{"name":"gross","type":"uint128"}],
		"outputs":[{"name":"net","type":"int128"},{"name":"gross","type":"uint128"}]},
		{"type":"function","name":"wide","inputs":[],"outputs":[{"name":"v","type":"uint256"}]}]`))
	require.NoError(t, err)
	args := a.Methods["f"].Outputs
	data, err := args.Pack(big.NewInt(-123), big.NewInt(456))
	require.NoError(t, err)

	var got struct {
		Net   *int256.Int
		Gross int256.Int
	}
	require.NoError(t, UnpackIntoInterface(&a, &got, "f", data))
	require.Equal(t, "-123", got.Net.Dec())
	require.Equal(t, "456", got.Gross.Dec())

	packed, err := PackArgs(args, got.Net, &got.Gross)
	require.NoError(t, err)
	require.Equal(t, data, packed)

	_, err = PackArgs(args, got.Net, got.Net) // negative into uint128
	require.Error(t, err)
	// A uint256 above 2^255 would read as negative, so the type is refused whatever the value.
	require.Error(t, UnpackIntoInterface(&a, new(int256.Int), "wide", data[:32]))
}
