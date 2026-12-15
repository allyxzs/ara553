.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara553-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara553 demo

grafico:
	./bin/ara553 grafico assets/grafico.svg

serve:
	./bin/ara553 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara553 demo > /dev/null
	./bin/ara553 analisar exemplo/mercado.json > /dev/null
	./bin/ara553 grafico /tmp/ara553-grafico-check.svg
	diff assets/grafico.svg /tmp/ara553-grafico-check.svg

clean:
	rm -f bin/.ara553-bin
