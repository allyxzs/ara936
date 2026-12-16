.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara936-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara936 demo

grafico:
	./bin/ara936 grafico assets/grafico.svg

serve:
	./bin/ara936 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara936 grafico /tmp/ara936-grafico-check.svg
	diff assets/grafico.svg /tmp/ara936-grafico-check.svg
	./bin/ara936 demo > /dev/null
	./bin/ara936 avaliar exemplo/historico.json > /dev/null

clean:
	rm -f bin/.ara936-bin
