#!/bin/sh
# Real Rust for the maps plugin. The rust/cargo RPMs are scratchbox stubs,
# and /root is hidden by the sfosbuild mount, so the toolchain lives here.
set -eu

export CARGO_HOME=/usr/local/cargo
export PATH="/usr/local/bin:${PATH}"

# 32-bit rustc links the host tools with -latomic. The SDK targets do not
# install that RPM. aarch64 rustc is not linked to it.
case $(uname -m) in
i486|i686|armv7l|armv7hl)
	zypper --non-interactive install --no-recommends libatomic
	;;
esac

# Pin the standalone tarball and the SHA-256 from
# https://static.rust-lang.org/dist/channel-rust-stable.toml
rust_ver=1.101.0
rust_date=2026-12-24
case $(uname -m) in
aarch64|arm64)
	triple=aarch64-unknown-linux-gnu
	sha256=d0f91aacd377d8f16d4b8eb6bb22e82bba763ac55764bcce113c94c10704e4f7
	;;
x86_64|amd64)
	triple=x86_64-unknown-linux-gnu
	sha256=1b475e3379079ae73240afe6dac0bef2c2319a8d999cd5a8f7eea708b59168fd
	;;
i486|i686)
	triple=i686-unknown-linux-gnu
	sha256=7dcf69753647872a5f50cf081f95d6b7c4881824bab8a35d4cf78f892977406b
	;;
armv7l|armv7hl)
	triple=armv7-unknown-linux-gnueabihf
	sha256=17a8890beaf1168b48b8c64d6957d93723cfe7ed434a6f80649bc8842efa0be4
	;;
*)
	echo "maps: unsupported architecture $(uname -m)" >&2
	exit 1
	;;
esac

if ! /usr/local/bin/rustc --version >/dev/null 2>&1; then
	tmp=$(mktemp -d)
	tarball="rust-${rust_ver}-${triple}.tar.gz"
	curl --proto '=https' --tlsv1.2 -fsSL \
		-o "$tmp/$tarball" \
		"https://static.rust-lang.org/dist/${rust_date}/${tarball}"
	echo "$sha256  $tarball" | (cd "$tmp" && sha256sum -c -)
	tar -xz -C "$tmp" -f "$tmp/$tarball"
	"$tmp/rust-${rust_ver}-${triple}/install.sh" --prefix=/usr/local --disable-ldconfig
	rm -rf "$tmp"
fi
rustc --version

if ! command -v cargo-about >/dev/null 2>&1; then
	cargo install cargo-about --locked --features cli --root /usr/local
fi
cargo-about --version

# The rust and cargo RPMs are scratchbox stubs earlier on PATH.
ln -sfn /usr/local/bin/rustc /usr/bin/rustc
ln -sfn /usr/local/bin/cargo /usr/bin/cargo
ln -sfn /usr/local/bin/cargo-about /usr/bin/cargo-about

cat > /etc/profile.d/cargadgetd-rust.sh << 'EOF'
export CARGO_HOME=/usr/local/cargo
export PATH="/usr/local/bin:${PATH}"
EOF
