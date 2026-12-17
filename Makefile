.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1200-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1200 demo
grafico:
	./bin/ara1200 grafico assets/grafico.svg
serve:
	./bin/ara1200 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1200 grafico /tmp/ara1200-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1200-grafico-check.svg
	./bin/ara1200 demo > /dev/null
	./bin/ara1200 analyze exemplo/vendas.json > /dev/null
clean:
	rm -f bin/.ara1200-bin
