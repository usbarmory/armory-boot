// Copyright (c) The armory-boot authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// This tool generates ML-DSA-87 key pairs, signs and verifies armory-boot
// configuration files.
//
// Its command line interface follows signify(1) conventions, the generated
// public key is in the format expected by the armory-boot `PUBLIC_KEY` build
// variable.

package main

import (
	"crypto/mldsa"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/usbarmory/armory-boot/config"
)

type Config struct {
	generate bool
	sign     bool
	verify   bool

	pubKey  string
	secKey  string
	message string
	sigFile string
}

var (
	conf   *Config
	params = config.Parameters
)

func init() {
	log.SetFlags(0)
	log.SetOutput(os.Stdout)

	conf = &Config{}

	flag.BoolVar(&conf.generate, "G", false, "generate a new key pair")
	flag.BoolVar(&conf.sign, "S", false, "sign a message")
	flag.BoolVar(&conf.verify, "V", false, "verify a message signature")

	flag.StringVar(&conf.pubKey, "p", "", "public key file")
	flag.StringVar(&conf.secKey, "s", "", "secret key file")
	flag.StringVar(&conf.message, "m", "", "message file (i.e. armory-boot.conf)")
	flag.StringVar(&conf.sigFile, "x", "", "signature file (default: <message>.sig)")
}

func writeNew(path string, buf []byte, perm os.FileMode) (err error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)

	if err != nil {
		return
	}

	if _, err = f.Write(buf); err != nil {
		f.Close()
		return
	}

	return f.Close()
}

func loadSecretKey(path string) (sk *mldsa.PrivateKey, err error) {
	seed, err := os.ReadFile(path)

	if err != nil {
		return
	}

	if sk, err = mldsa.NewPrivateKey(params, seed); err != nil {
		return nil, fmt.Errorf("invalid secret key, %v", err)
	}

	return
}

func loadPublicKey(path string) (pk *mldsa.PublicKey, err error) {
	buf, err := os.ReadFile(path)

	if err != nil {
		return
	}

	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(buf)))

	if err != nil {
		return nil, fmt.Errorf("invalid public key encoding, %v", err)
	}

	if pk, err = mldsa.NewPublicKey(params, raw); err != nil {
		return nil, fmt.Errorf("invalid public key, %v", err)
	}

	return
}

func generate() (err error) {
	if len(conf.pubKey) == 0 || len(conf.secKey) == 0 {
		return errors.New("-p and -s are required")
	}

	sk, err := mldsa.GenerateKey(params)

	if err != nil {
		return
	}

	pub := base64.StdEncoding.EncodeToString(sk.PublicKey().Bytes())

	if err = writeNew(conf.secKey, sk.Bytes(), 0600); err != nil {
		return
	}

	if err = writeNew(conf.pubKey, []byte(pub+"\n"), 0644); err != nil {
		return
	}

	log.Printf("generated %s key pair (secret:%s public:%s)", params, conf.secKey, conf.pubKey)

	return
}

func sign() (err error) {
	if len(conf.secKey) == 0 || len(conf.message) == 0 {
		return errors.New("-s and -m are required")
	}

	sk, err := loadSecretKey(conf.secKey)

	if err != nil {
		return
	}

	msg, err := os.ReadFile(conf.message)

	if err != nil {
		return
	}

	sig, err := sk.Sign(nil, msg, &mldsa.Options{})

	if err != nil {
		return
	}

	if err = writeNew(conf.sigFile, sig, 0644); err != nil {
		return
	}

	log.Printf("signed %s (%d bytes) to %s", conf.message, len(msg), conf.sigFile)

	return
}

func verify() (err error) {
	if len(conf.pubKey) == 0 || len(conf.message) == 0 {
		return errors.New("-p and -m are required")
	}

	pk, err := loadPublicKey(conf.pubKey)

	if err != nil {
		return
	}

	msg, err := os.ReadFile(conf.message)

	if err != nil {
		return
	}

	sig, err := os.ReadFile(conf.sigFile)

	if err != nil {
		return
	}

	if err = mldsa.Verify(pk, msg, sig, nil); err != nil {
		return fmt.Errorf("invalid signature, %v", err)
	}

	log.Printf("signature verified")

	return
}

func main() {
	var err error

	flag.Parse()

	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "Unexpected arguments: %q\n", flag.Args())
		flag.Usage()
		os.Exit(1)
	}

	modes := 0

	for _, m := range []bool{conf.generate, conf.sign, conf.verify} {
		if m {
			modes += 1
		}
	}

	if modes > 1 {
		log.Fatal("only one of -G, -S, -V can be specified")
	}

	if len(conf.sigFile) == 0 && len(conf.message) > 0 {
		conf.sigFile = conf.message + ".sig"
	}

	switch {
	case conf.generate:
		err = generate()
	case conf.sign:
		err = sign()
	case conf.verify:
		err = verify()
	default:
		flag.PrintDefaults()
	}

	if err != nil {
		log.Fatal(err)
	}
}
