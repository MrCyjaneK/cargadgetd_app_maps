clone_all:
	git submodule update --init --recursive
	third-party/maplibre-native-ffi/tools/deps/sync-submodules
test:
	sfosbuild shell 5.1.0.11 aarch64 sh -c "go test ./..."