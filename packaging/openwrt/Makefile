# Development staging only. There is no target that installs into a live router.
ARCH ?= arm64
ROOT := ../../build/openwrt-$(ARCH)
DATA := $(ROOT)/usr/share/mihomowrt-demo

.PHONY: stage
stage:
	install -d "$(ROOT)/usr/libexec" "$(DATA)/web/assets" "$(DATA)/fixtures"
	install -m 0755 ../../build/manager-linux-$(ARCH) "$(ROOT)/usr/libexec/mihomowrt-demo"
	install -m 0644 ../../web/dist/index.html "$(DATA)/web/"
	install -m 0644 ../../web/dist/assets/* "$(DATA)/web/assets/"
	install -m 0644 ../../tests/fixtures/*.yaml "$(DATA)/fixtures/"
