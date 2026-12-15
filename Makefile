.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara537-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara537 demo

grafico:
	./bin/ara537 grafico assets/grafico.svg

serve:
	./bin/ara537 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara537 grafico /tmp/ara537-grafico-check.svg
	diff assets/grafico.svg /tmp/ara537-grafico-check.svg
	./bin/ara537 demo > /dev/null

clean:
	rm -f bin/.ara537-bin
