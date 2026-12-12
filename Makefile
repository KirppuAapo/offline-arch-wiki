CMD ?=
AWP ?=

ifneq ($(strip $(CMD)$(AWP)),)
.PHONY: io/config.json
endif

ifeq ($(strip $(CMD)),)
CMD := wofi -i -d
endif

ifeq ($(strip $(AWP)),)
AWP := /usr/share/doc/arch-wiki/html/en
endif

offline-arch-wiki: main.go io/config.json config/config.go io/io.go
	go build -o offline-arch-wiki .

io/config.json: generate-config.sh
	@echo "Using CMD=\"$(CMD)\", set with (make CMD=\"...\")."
	@echo "Using AWP=\"$(AWP)\", set with (make AWP=\"...\")."
	@./generate-config.sh "$(CMD)" "$(AWP)"

install: offline-arch-wiki
	@echo "Copying binary to /usr/bin/offline-arch-wiki."
	@sudo cp ./offline-arch-wiki /usr/bin/offline-arch-wiki
	@echo "Install complete."

