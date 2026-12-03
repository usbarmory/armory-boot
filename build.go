// Copyright (c) The armory-boot authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package main

// Build time variables
var (
	// Build information
	Build    string
	Revision string

	// Boot device
	Boot  string
	Start string

	// Configuration file
	ConfigPath    string
	SignaturePath string

	// Authentication key
	PublicKeyStr string
)
