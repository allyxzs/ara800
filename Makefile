.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara800-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara800 demo

grafico:
	./bin/ara800 grafico assets/grafico.svg

serve:
	./bin/ara800 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara800 grafico /tmp/ara800-grafico-check.svg
	diff assets/grafico.svg /tmp/ara800-grafico-check.svg
	./bin/ara800 demo > /dev/null

clean:
	rm -f bin/.ara800-bin
