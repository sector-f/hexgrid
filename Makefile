# The images target regenerates every committed image: the card images of the
# landing page of "hexgrid serve" and the examples of each generator and of the
# tilted and city views. Each
# generate.sh script builds its own copy of the hexgrid program.

example_scripts := $(wildcard generators/*/examples/generate.sh) skyline/examples/generate.sh

.PHONY: images
images:
	cmd/hexgrid/internal/servecmd/web/images/generate.sh
	@for script in $(example_scripts); do \
		echo "$$script"; \
		"$$script" || exit 1; \
	done
