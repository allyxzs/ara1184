.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1184-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1184 demo
grafico:
	./bin/ara1184 grafico assets/grafico.svg
serve:
	./bin/ara1184 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1184 grafico /tmp/ara1184-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1184-grafico-check.svg
	./bin/ara1184 demo > /dev/null
	./bin/ara1184 analyze exemplo/dados.json > /dev/null
clean:
	rm -f bin/.ara1184-bin
