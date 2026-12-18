.PHONY: build test demo grafico serve assets check clean
build:
	./bin/ara1672 --version
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1672 demo
grafico:
	./bin/ara1672 grafico assets/grafico.svg
serve:
	./bin/ara1672 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1672 grafico .grafico-check.svg
	diff assets/grafico.svg .grafico-check.svg
	rm -f .grafico-check.svg
	./bin/ara1672 demo > /dev/null
	./bin/ara1672 analyze exemplo/items.json > /dev/null
clean:
	rm -f bin/.ara1672-bin
