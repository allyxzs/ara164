.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara164-bin .

test:
	go vet ./...
	go test ./... -count=1 -v

demo:
	./bin/ara164 demo

grafico:
	./bin/ara164 grafico assets/grafico.svg

serve:
	./bin/ara164 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara164 grafico /tmp/ara164-grafico-check.svg
	diff assets/grafico.svg /tmp/ara164-grafico-check.svg
	./bin/ara164 demo > /dev/null
	./bin/ara164 planejar exemplo/tarefas.json > /dev/null

clean:
	rm -f bin/.ara164-bin
