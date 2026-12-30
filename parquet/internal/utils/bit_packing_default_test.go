// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package utils

import (
	"bytes"
	"io"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"
)

func packLSB32(values []uint32, width int) []byte {
	packed := make([]byte, (len(values)*width+7)/8)
	bit := 0
	for _, v := range values {
		for b := range width {
			packed[bit/8] |= byte(v>>b&1) << (bit % 8)
			bit++
		}
	}
	return packed
}

func TestUnpack32DefaultAllWidths(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 99))

	// Width 0 fills output groups of 32 with zeros without reading from in.
	outZero := make([]uint32, 65)
	for i := range outZero {
		outZero[i] = 0xdeadbeef
	}
	n, err := unpack32Default(bytes.NewReader(nil), outZero, 0)
	require.NoError(t, err)
	require.Equal(t, 64, n)
	for i := range 64 {
		require.Zero(t, outZero[i])
	}
	require.Equal(t, uint32(0xdeadbeef), outZero[64])

	for width := 1; width <= 32; width++ {
		values := make([]uint32, 128)
		for i := range values {
			values[i] = rng.Uint32() >> (32 - width)
		}
		packed := packLSB32(values, width)

		for _, count := range []int{0, 1, 31, 32, 33, 64, 96, 128} {
			out := make([]uint32, count)
			got, err := unpack32Default(bytes.NewReader(packed), out, width)
			require.NoError(t, err, "width=%d count=%d", width, count)
			want := count / 32 * 32
			require.Equal(t, want, got, "width=%d count=%d", width, count)
			require.Equal(t, values[:want], out[:want], "width=%d count=%d", width, count)
		}

		// Short input stops at the last complete 32-value group and reports the read error.
		out := make([]uint32, 128)
		short := packed[:2*width*4+1]
		got, err := unpack32Default(bytes.NewReader(short), out, width)
		require.ErrorIs(t, err, io.ErrUnexpectedEOF, "width=%d", width)
		require.Equal(t, 64, got, "width=%d", width)
		require.Equal(t, values[:64], out[:64], "width=%d", width)
	}
}
