# The images target regenerates every committed SVG: the card images of the landing
# page of "hexgrid serve" and the examples of each generator. Each generate.sh script
# builds its own copy of the hexgrid program.
#
# The example-pictures target regenerates the small pictures of the examples that the
# generator pages show. It is separate because it needs rsvg-convert, and because the
# pixels can depend on the version of that program. CI runs only the images target,
# and it fails if a file changes.

example_scripts := $(wildcard generators/*/examples/generate.sh)

.PHONY: images example-pictures
images:
	cmd/hexgrid/internal/servecmd/web/images/generate.sh
	@for script in $(example_scripts); do \
		echo "$$script"; \
		"$$script" || exit 1; \
	done

example-pictures:
	go run ./cmd/hexgrid/internal/servecmd/web/examples/generate.go
