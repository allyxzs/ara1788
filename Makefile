.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1788-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1788 demo
grafico:
	./bin/ara1788 grafico assets/grafico.svg
serve:
	./bin/ara1788 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1788 grafico /tmp/ara1788-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1788-grafico-check.svg
	./bin/ara1788 demo > /dev/null
	./bin/ara1788 analyze exemplo/partida.json > /dev/null
clean:
	rm -f bin/.ara1788-bin
