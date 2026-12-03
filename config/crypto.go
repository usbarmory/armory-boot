// Copyright (c) The armory-boot authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package config

import (
	"crypto/mldsa"
	"encoding/base64"
	"fmt"
	"strings"
)

// Parameters is initialized with the default public key parameters for
// armory-boot configuration authentication.
var Parameters = mldsa.MLDSA87()

// Verify authenticates an input against an ML-DSA signature.
func Verify(buf []byte, sig []byte, pubKey string) (err error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(pubKey))

	if err != nil {
		return fmt.Errorf("invalid public key encoding, %v", err)
	}

	pk, err := mldsa.NewPublicKey(Parameters, raw)

	if err != nil {
		return fmt.Errorf("invalid public key, %v", err)
	}

	if err = mldsa.Verify(pk, buf, sig, nil); err != nil {
		return fmt.Errorf("invalid signature, %v", err)
	}

	return nil
}
