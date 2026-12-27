#!/bin/sh
set -eu
src=${1:?repo root}
ffi=$src/third-party/maplibre-native-ffi
vendor=$src/third-party/cargo-vendor
mln=$ffi/third_party/mln-rs
build=/var/tmp/cargadgetd-maplibre
prefix=$src/_out/maplibre

export CARGO_HOME=/usr/local/cargo
export PATH="/usr/local/bin:${PATH}"
if ! command -v cargo >/dev/null 2>&1 || cargo --version 2>&1 | grep -q stub; then
	echo "maps: need the SDK image Rust at /usr/local/bin (the /usr/bin/cargo RPM is a scratchbox stub)" >&2
	exit 1
fi
if ! rustc --version >/dev/null 2>&1; then
	echo "maps: rustc is not usable" >&2
	exit 1
fi
command -v cargo-about >/dev/null 2>&1 || {
	echo "maps: cargo-about is not on PATH (the SDK image installs it to /usr/local/bin)" >&2
	exit 1
}
for need in "$ffi/CMakeLists.txt" "$vendor" "$mln/Cargo.toml" "$mln/ffi/c/Cargo.toml"; do
	if [ ! -e "$need" ]; then
		echo "maps: missing $need" >&2
		exit 1
	fi
done

mkdir -p "$ffi/.cargo"
cat > "$ffi/.cargo/config.toml" << EOF
[source.crates-io]
replace-with = "vendored-sources"

[source.vendored-sources]
directory = "$vendor"
EOF
export CARGO_NET_OFFLINE=true

case $(uname -m) in
aarch64|arm64)
	mln_arch=arm64
	mln_platform=linux-gnu-arm64
	mln_zig=aarch64-linux-gnu
	mln_rust=aarch64-unknown-linux-gnu
	mln_artifact=sailfish-aarch64-egl
	;;
i486|i686)
	mln_arch=i686
	mln_platform=linux-gnu-i686
	mln_zig=i686-linux-gnu
	mln_rust=i686-unknown-linux-gnu
	mln_artifact=sailfish-i686-egl
	;;
armv7l|armv7hl)
	mln_arch=armv7
	mln_platform=linux-gnu-armv7
	mln_zig=armv7-linux-gnueabihf
	mln_rust=armv7-unknown-linux-gnueabihf
	mln_artifact=sailfish-armv7-egl
	;;
*)
	echo "maps: unsupported architecture $(uname -m)" >&2
	exit 1
	;;
esac

cmake -S "$ffi" -B "$build" \
	-DCMAKE_BUILD_TYPE=Release \
	-DCMAKE_INSTALL_PREFIX="$prefix" \
	-DCMAKE_INSTALL_LIBDIR=lib \
	-DCMAKE_MODULE_PATH="$src/third-party/cmake" \
	-DMLN_FFI_RENDER_BACKENDS="opengl" \
	-DMLN_FFI_TARGET_ARCHITECTURE="$mln_arch" \
	-DMLN_FFI_TARGET_PLATFORM="$mln_platform" \
	-DMLN_FFI_ZIG_TARGET="$mln_zig" \
	-DMLN_FFI_RUST_TARGET="$mln_rust" \
	-DMLN_FFI_ARTIFACT_NAME="$mln_artifact" \
	-DMLN_FFI_CARGO_TARGET_DIR="$build/cargo" \
	-DBUILD_TESTING=OFF
cmake --build "$build" -j"$(nproc)"
cmake --install "$build"
rm -f "$prefix"/lib/libmaplibre-native-c.so "$prefix"/lib/libmaplibre-native-c.so.*

if [ ! -f "$prefix/lib/libmaplibre-native-c.a" ]; then
	echo "maps: cmake install did not produce libmaplibre-native-c.a" >&2
	exit 1
fi
if [ ! -f "$prefix/share/pkgconfig/maplibre-native-c.pc" ] && [ ! -f "$prefix/lib/pkgconfig/maplibre-native-c.pc" ]; then
	mkdir -p "$prefix/share/pkgconfig"
	cat > "$prefix/share/pkgconfig/maplibre-native-c.pc" << EOF
prefix=$prefix
libdir=\${prefix}/lib
includedir=\${prefix}/include
Name: maplibre-native-c
Description: MapLibre Native C API, static, Sailfish EGL
Version: 0.1.0
Cflags: -I\${includedir}
Libs: -L\${libdir} -lmaplibre-native-c -ldl -lm -pthread
EOF
fi
