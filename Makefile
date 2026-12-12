CMD ?=
AWP ?=

offline-arch-wiki: main.go io/config.json config/config.go io/io.go
	go build -o offline-arch-wiki .

io/config.json: generate-config.sh
	@if [ -z "$(strip $(CMD))" ]; then \
		cmd="wofi -i -d"; \
		echo "Using default \"wofi -i -d\", set with (make -B CMD=\"...\")."; \
	else \
		cmd="$(CMD)"; \
	fi; \
	if [ -z "$(strip $(AWP))" ]; then \
		awp="/usr/share/doc/arch-wiki/html/en"; \
		echo "Using default \"/usr/share/doc/arch-wiki\", set with (make -B AWP=\"...\")."; \
	else \
		awp="$(AWP)"; \
	fi; \
	./generate-config.sh "$$cmd" "$$awp"

install: offline-arch-wiki
	@echo "Copying binary to /usr/bin/offline-arch-wiki."
	@sudo cp ./offline-arch-wiki /usr/bin/offline-arch-wiki
	@echo "Install complete."
