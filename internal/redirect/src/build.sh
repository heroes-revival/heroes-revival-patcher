#!/bin/sh
# Makes ../redirect.bin from redirect.c, display.c and server.c. Needs clang and lld (any
# recent LLVM). Only needed after changing them: the result is part of the
# project.
set -e
cd "$(dirname "$0")"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
flags="--target=armv7a-linux-androideabi21 -mthumb -mfloat-abi=softfp -fPIC -nostdlib -ffreestanding -fno-builtin -Os -fvisibility=hidden -fno-unwind-tables -fno-asynchronous-unwind-tables -fno-ident"
link="-fuse-ld=lld -shared -Wl,--hash-style=both -Wl,-z,max-page-size=4096 -Wl,--build-id=none -Wl,-s"
# Empty stand-ins for libraries of the phone: only their names and the names
# of their functions end up in the result.
standin() {
	lib=$1; shift
	: > "$work/$lib.c"
	for f in "$@"; do echo "__attribute__((visibility(\"default\"))) void $f(void) {}" >> "$work/$lib.c"; done
	clang $flags $link -Wl,-soname,$lib -o "$work/$lib" "$work/$lib.c"
}
standin libdl.so dlopen dlsym
standin libc.so calloc free memcpy __aeabi_memcpy __system_property_get open read close dup2 mkdir fork execve _exit socket connect usleep waitpid
standin liblog.so __android_log_write
standin libNwIAQ.so
clang $flags $link -Wl,--no-undefined -Wl,-soname,libNwIAP.so -Wl,--no-as-needed -o ../redirect.bin redirect.c display.c server.c \
	"$work/libNwIAQ.so" "$work/libdl.so" "$work/libc.so" "$work/liblog.so"
