FLAGS := -o:size -use-single-module

.PHONY: run build build-linux build-mac clean debug debugserver

debug:
	odin build . -debug -o:none -out:build/clearmind-debug

debugserver: debug
	gdbserver :2345 build/clearmind-debug

debugstart:
	gdb ./build/clearmind-debug -ex 'target remote:2345'

run:
		odin run . -o:none

build:
		odin build . $(FLAGS) -out:build/clearmind

build-linux:
		odin build . $(FLAGS) -target:linux_amd64 -out:build/clearmind-linux-amd64

build-mac:
		odin build . $(FLAGS) -target:darwin_arm64 -out:build/clearmind-darwin-arm64

clean:
	rm -f build/clearmind build/clearmind-linux build/clearmind-mac
