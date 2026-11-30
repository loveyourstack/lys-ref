
# variables
TODAY         := $(shell date +%Y-%m-%d)
ONE_MONTH_AGO := $(shell date -d '1 month ago' +%Y-%m-%d)

# install CLI (must use this when testing so that latest config is always used)
.PHONY: cli
cli:
	sudo cp ref_config.toml /usr/local/etc
	go install ./cmd/refcli

# (re-)create dev database
.PHONY: db
db: cli
	refcli createDb
	refcli dm aggCampPerf
	refcli admin installLysPgMon
	refcli admin checkDb
	refcli pub addFakeUpdates
	refcli ecb sync currencies
	refcli ecb sync xr $(ONE_MONTH_AGO) $(TODAY)

# (re-)create test database
.PHONY: testdb
testdb: cli
	refcli createDb test
	refcli dm aggCampPerf
	refcli admin installLysPgMon
	refcli admin checkDb
	refcli pub addFakeUpdates

# reset db data
.PHONY: resetdbdata
resetdbdata: cli
	refcli resetDbData
	refcli dm aggCampPerf
	refcli admin checkDb

###########################################################

# http server start
.PHONY: srv
srv:
	go run ./cmd/refsrv

# Supplier API server start
.PHONY: supp
supp:
	go run ./cmd/suppsrv

# mcp server start
.PHONY: mcp
mcp:
	go run ./cmd/mcpsrv

# db listener start
.PHONY: lis
lis:
	go run ./cmd/reflis

#######

PROTO_FILES := $(shell find . -type f -name '*.proto' -not -path './.git/*')

# generate protobuf code (using @ to suppress Make's command echo, since list of files can be long. stdout and stderr are unaffected)
.PHONY: genpb
genpb:
	@protoc --go_out=. --go_opt=module=github.com/loveyourstack/lys-ref \
		--go-grpc_out=. --go-grpc_opt=module=github.com/loveyourstack/lys-ref \
		$(PROTO_FILES)

# gRPC server start
.PHONY: rpc
rpc: genpb
	go run ./cmd/rpcsrv

###########################################################

# create test database and run all tests
.PHONY: tests
tests: testdb
	# -p 1: packages share one test database, and some tests empty tables that others read
	go test -race -p 1 ./...

# check for known vulnerabilities
.PHONY: vulncheck
vulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# check for potential nil pointer panics
.PHONY: nilcheck
nilcheck:
	go run go.uber.org/nilaway/cmd/nilaway@latest -exclude-test-files ./...

# check for unhandled errors
.PHONY: errcheck
errcheck:
	go run github.com/kisielk/errcheck@latest ./...

# check for unused functions
.PHONY: unused
unused:
	go run golang.org/x/tools/cmd/deadcode@latest -test ./...

# see what go fix would do
  # to run fixes: go fix ./...
  # to exclude certain fixes, e.g. embedlit: go fix -diff -embedlit=false ./...
.PHONY: fixdiff
fixdiff:
	go fix -diff ./...

###########################################################

# build CLI
.PHONY: clib
clib:
	go build -o ./bin ./cmd/refcli

# build MCP server
.PHONY: mcpb
mcpb:
	go build -o ./bin ./cmd/mcpsrv

# build ref server
.PHONY: srvb
srvb:
	go build -o ./bin ./cmd/refsrv

# build supplier API server
.PHONY: suppb
suppb:
	go build -o ./bin ./cmd/suppsrv

# build db listener
.PHONY: lisb
lisb:
	go build -o ./bin ./cmd/reflis

# build gRPC server
.PHONY: rpcb
rpcb: genpb
	go build -o ./bin ./cmd/rpcsrv

# build all apps
.PHONY: build
build: clib mcpb srvb suppb lisb rpcb

###########################################################

# build and copy CLI to remote
.PHONY: copycli
copycli: clib
	rsync -az -e ssh ./bin/refcli lysref:/home/ubuntu/bin

# build and copy MCP server to remote
.PHONY: copymcp
copymcp: mcpb
	rsync -az -e ssh ./bin/mcpsrv lysref:/home/ubuntu/bin

# build and copy ref server to remote
.PHONY: copysrv
copysrv: srvb
	rsync -az -e ssh ./bin/refsrv lysref:/home/ubuntu/bin

# build and copy supplier API server to remote
.PHONY: copysupp
copysupp: suppb
	rsync -az -e ssh ./bin/suppsrv lysref:/home/ubuntu/bin

# build and copy db listener to remote
.PHONY: copylis
copylis: lisb
	rsync -az -e ssh ./bin/reflis lysref:/home/ubuntu/bin

# build and copy gRPC server to remote
.PHONY: copyrpc
copyrpc: rpcb
	rsync -az -e ssh ./bin/rpcsrv lysref:/home/ubuntu/bin

# build and copy ui/dist to remote
.PHONY: copyui
copyui:
	pnpm --dir frontend/lys-ref-ui build
	rsync --delete -az -e ssh ./frontend/lys-ref-ui/dist/ lysref:/home/ubuntu/frontend