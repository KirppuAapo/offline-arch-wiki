CMD ?=
AWP ?=

offline-arch-wiki: main.go config/config.json config/config.go os/os.go parser/parser.go io/io.go
	go build -o offline-arch-wiki .

config/config.json: generate-config.sh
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

