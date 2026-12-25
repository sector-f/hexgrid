# The images target regenerates every committed image: the card images of the
# landing page of "hexgrid serve", the examples of each generator, and the small
# pictures of the examples that the generator pages show. Each generate.sh script
# builds its own copy of the hexgrid program.

example_scripts := $(wildcard generators/*/examples/generate.sh)

.PHONY: images
images:
	cmd/hexgrid/internal/servecmd/web/images/generate.sh
	@for script in $(example_scripts); do \
		echo "$$script"; \
		"$$script" || exit 1; \
	done
	go run ./cmd/hexgrid/internal/servecmd/web/examples/generate.go
