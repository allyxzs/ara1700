.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1700-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1700 demo
grafico:
	./bin/ara1700 grafico assets/grafico.svg
serve:
	./bin/ara1700 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1700 grafico /tmp/ara1700-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1700-grafico-check.svg
	./bin/ara1700 demo > /dev/null
	./bin/ara1700 analyze exemplo/partida.json > /dev/null
clean:
	rm -f bin/.ara1700-bin
