.PHONY: build lint test diagrams

build:
	pnpm run build

lint:
	pnpm run lint

test:
	pnpm test

# Re-render the landing page's facet diagrams into content/public/diagrams.
# diagrams/landing is its own facet consumer root, so facet resolves its own
# Tailwind rather than the site's. --inline writes a static snapshot with the
# arrows baked in and no document runtime script, so each figure is ~160 KB.
diagrams:
	cd diagrams/landing && facet html how-gavel-works.tsx how-gavel-works-narrow.tsx --live --inline -o ../../content/public/diagrams
