.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1580-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara1580 demo
grafico:
	./bin/ara1580 grafico assets/grafico.svg
serve:
	./bin/ara1580 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1580 grafico /tmp/ara1580-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1580-grafico-check.svg
	./bin/ara1580 demo > /dev/null
	./bin/ara1580 track exemplo/subscriptions.json > /dev/null
clean:
	rm -f bin/.ara1580-bin
