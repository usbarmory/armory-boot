// Copyright (c) The armory-boot authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build tamago

package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"

	"github.com/usbarmory/tamago/soc/nxp/imx6ul"
)

func init() {
	if imx6ul.DCP != nil {
		imx6ul.DCP.Init()
	}
}

// CompareHash computes a SHA256 checksum of the input data, using hardware
// acceleration (NXP DCP), and compares the computed hash with the one passed
// as a string with only hexadecimal characters and even length.
//
// As this function is meant for pre-boot use, the entire input buffer is
// copied in a DMA region for DCP consumption in a single pass, rather than
// buffering over multiple passes, to reduce DCP command overhead. When used in
// other contexts callers must ensure that enough DMA space is available.
//
// This function is only meant to be used with `GOOS=tamago GOARCH=arm` on
// i.MX6 targets.
func CompareHash(buf []byte, s string) (valid bool) {
	var sum [32]byte
	var err error

	switch {
	case imx6ul.CAAM != nil:
		sum, err = imx6ul.CAAM.Sum256(buf)
	case imx6ul.DCP != nil:
		sum, err = imx6ul.DCP.Sum256(buf)
	default:
		sum = sha256.Sum256(buf)
	}

	if err != nil {
		return false
	}

	hash, err := hex.DecodeString(s)

	if err != nil {
		return false
	}

	return bytes.Equal(sum[:], hash)
}
