CMD ?=
AWP ?=

offline-arch-wiki: main.go config.yaml os/os.go parser/parser.go
	go build -o offline-arch-wiki .

config.yaml: generate-config.sh
	@if [ -z "$(strip $(CMD))" ]; then \
		CMD="wofi -d"; \
		echo "Using default \"wofi -d\", set with (make -B CMD=\"...\")."; \
	fi; \
	if [ -z "$(strip $(AWP))" ]; then \
		AWP="/usr/share/doc/arch-wiki"; \
		echo "Using default \"/usr/share/doc/arch-wiki\", set with (make -B AWP=\"...\")."; \
	fi; \
	./generate-config.sh "$(CMD)" "/usr/share/doc/arch-wiki"

