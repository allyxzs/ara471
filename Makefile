.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara471-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara471 demo

grafico:
	./bin/ara471 grafico assets/grafico.svg

serve:
	./bin/ara471 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara471 grafico /tmp/ara471-grafico-check.svg
	diff assets/grafico.svg /tmp/ara471-grafico-check.svg
	./bin/ara471 demo > /dev/null

clean:
	rm -f bin/.ara471-bin
