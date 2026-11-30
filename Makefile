clone_all:
	git submodule update --init --recursive
	third-party/maplibre-native-ffi/tools/deps/sync-submodules