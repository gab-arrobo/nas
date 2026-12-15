// Copyright 2019 free5GC.org
//
// SPDX-License-Identifier: Apache-2.0
//

package nasConvert

func PSIToBooleanArray(buf []uint8) (array [16]bool) {
	if len(buf) < 2 {
		return
	}
	for i := range uint8(16) {
		if (buf[i/8] & (1 << (i % 8))) > 0 {
			array[i] = true
		}
	}
	return
}

func PSIToBuf(array [16]bool) []uint8 {
	var buf [2]uint8
	for i := range uint8(16) {
		if array[i] {
			buf[i/8] |= (1 << (i % 8))
		}
	}
	return buf[:]
}
