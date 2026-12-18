.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1988-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1988 demo
grafico:
	./bin/ara1988 grafico assets/grafico.svg
serve:
	./bin/ara1988 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1988 grafico /tmp/ara1988-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1988-grafico-check.svg
	./bin/ara1988 demo > /dev/null
	./bin/ara1988 plan exemplo/plan.json > /dev/null
clean:
	rm -f bin/.ara1988-bin
