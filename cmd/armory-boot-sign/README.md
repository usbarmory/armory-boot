Introduction
============

This tool generates [ML-DSA](https://csrc.nist.gov/pubs/fips/204/final)
(ML-DSA-87) key pairs and signs, or verifies, `armory-boot` configuration
files.

Its command line interface follows [signify](https://man.openbsd.org/signify)
conventions, the generated public key is in the format expected by the
`armory-boot` `PUBLIC_KEY` build variable.

Installation
============

You can automatically download, compile and install the utility, under your
GOPATH, as follows:

```
go install github.com/usbarmory/armory-boot/cmd/armory-boot-sign@latest
```

Alternatively you can manually compile it from source:

```
git clone https://github.com/usbarmory/armory-boot
cd armory-boot && make armory-boot-sign
```

Usage
=====

```
  -G	generate a new key pair
  -S	sign a message
  -V	verify a message signature
  -m string
    	message file (i.e. armory-boot.conf)
  -p string
    	public key file
  -s string
    	secret key file
  -x string
    	signature file (default: <message>.sig)
```

Key generation:

```
armory-boot-sign -G -p armory-boot.pub -s armory-boot.sec
```

The secret key file contains the 32 bytes ML-DSA seed, it must be kept
confidential. The public key file contains the base64 encoded public key, its
path is to be passed at `armory-boot` compilation:

```
make imx_signed ... PUBLIC_KEY=armory-boot.pub
```

Signature generation:

```
armory-boot-sign -S -s armory-boot.sec -m armory-boot.conf -x armory-boot.conf.sig
```

Signature verification:

```
armory-boot-sign -V -p armory-boot.pub -m armory-boot.conf -x armory-boot.conf.sig
```

Existing key and signature files are never overwritten.

Authors
=======

Andrea Barisani  
andrea@inversepath.com  

License
=======

armory-boot | https://github.com/usbarmory/armory-boot  
Copyright (c) The armory-boot authors. All Rights Reserved.

These source files are distributed under the BSD-style license found in the
[LICENSE](https://github.com/usbarmory/armory-boot/blob/master/LICENSE) file.
