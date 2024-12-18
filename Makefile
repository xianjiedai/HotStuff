export GLOG = warn
export BINLOG = warn
export HTTPLOG = warn
export GORACE = halt_on_error=1
export GNODES = 10
# how many benchmark iterations to average on
export BENCHTIME = "10x"

all: lint vet test

test: test_hw0 test_hw1 test_hw2 test_hw3

test_hw0: test_unit_hw0 test_int_hw0
test_hw1: test_unit_hw1 test_int_hw1
test_hw2: test_unit_hw2 test_int_hw2
test_hw3: test_unit_hw3 test_int_hw3

test_unit_hw0:
	go test -timeout 2m -v -race -run Test_HW0 ./peer/tests/unit

test_unit_hw1:
	go test -timeout 2m -v -race -run Test_HW1 ./peer/tests/unit

test_unit_hw2:
	go test -timeout 2m -v -race -run Test_HW2 ./peer/tests/unit

test_unit_hw3:
	go test -timeout 2m -v -race -run Test_HW3 ./peer/tests/unit

test_unit_hotstuff:
	go test -timeout 2m -v -race -run Test_Hotstuff ./peer/tests/unit


test_int_hw0:
	go test -timeout 5m -v -race -run Test_HW0 ./peer/tests/integration

test_int_hw1:
	go test -timeout 5m -v -race -run Test_HW1 ./peer/tests/integration

test_int_hw2:
	go test -timeout 5m -v -race -run Test_HW2 ./peer/tests/integration

test_int_hw3:
	go test -timeout 5m -v -race -run Test_HW3 ./peer/tests/integration

test_int_hotstuff:
	go test -timeout 5m -v -race -run Test_Hotstuff ./peer/tests/integration



# JSONIFY is set to "-json" in CI to format for GitHub, empty for displaying locally
# || true allows to ignore error code and allow for smoother output logging
test_bench_hw1:
	@GLOG=no go test -v ${JSONIFY} -timeout 15m -run Test_HW1 -v -count 1 --tags=performance -benchtime=${BENCHTIME} ./peer/tests/perf/ || true

test_bench_hw2:
	@GLOG=no go test -v ${JSONIFY} -timeout 21m -run Test_HW2 -v -count 1 --tags=performance -benchtime=3x ./peer/tests/perf/ || true

test_bench_hw3: test_bench_hw3_tlc test_bench_hw3_consensus

test_bench_hw3_tlc:
	@GLOG=no go test -v ${JSONIFY} -timeout 15s -run Test_HW3_BenchmarkTLC -v -count 1 --tags=performance -benchtime=${BENCHTIME} ./peer/tests/perf/ || true

test_bench_hw3_consensus:
	@GLOG=no go test -v ${JSONIFY} -timeout 12m -run Test_HW3_BenchmarkConsensus -v -count 1 --tags=performance -benchtime=${BENCHTIME} ./peer/tests/perf/ || true


test_bench_hotstuff: test_bench_hotstuff_throughput test_bench_hotstuff_scalability test_bench_hotstuff_leader_failure


test_bench_hotstuff_throughput: test_bench_hotstuff3_throughput test_bench_hotstuff2_throughput

test_bench_hotstuff3_throughput:
	@GLOG=no go test -v ${JSONIFY} -timeout 12m -run Test_Hotstuff_Throughput_Latency ./peer/tests/perf/ || true

test_bench_hotstuff2_throughput:
	@GLOG=no go test -v ${JSONIFY} -timeout 12m -run Test_Hotstuff2_Throughput_Latency ./peer/tests/perf/ || true



test_bench_hotstuff_scalability: test_bench_hotstuff3_scalability test_bench_hotstuff2_scalability

test_bench_hotstuff3_scalability:
	@GLOG=no go test -v ${JSONIFY} -timeout 12m -run Test_Hotstuff_Nodes_Latency ./peer/tests/perf/ || true

test_bench_hotstuff2_scalability:
	@GLOG=no go test -v ${JSONIFY} -timeout 12m -run Test_Hotstuff2_Nodes_Latency ./peer/tests/perf/ || true


test_bench_hotstuff_leader_failure: test_bench_hotstuff_crashing_node test_bench_hotstuff3_gradually test_bench_hotstuff2_gradually test_bench_hotstuff3_immediately test_bench_hotstuff2_immediately


test_bench_hotstuff_crashing_node:
	@GLOG=no go test -v ${JSONIFY} -timeout 12m -run Test_Hotstuff_Throughput_Crashing_Node ./peer/tests/perf/ || true

test_bench_hotstuff3_gradually:
	@GLOG=no go test -v ${JSONIFY} -timeout 12m -run Test_Hotstuff_Nodes_Gradually_Crash ./peer/tests/perf/ || true
test_bench_hotstuff2_gradually:
	@GLOG=no go test -v ${JSONIFY} -timeout 12m -run Test_Hotstuff_2chain_Nodes_Gradually_Crash ./peer/tests/perf/ || true

test_bench_hotstuff3_immediately:
	@GLOG=no go test -v ${JSONIFY} -timeout 12m -run Test_Hotstuff_2chain_Nodes_Immediately_Crash ./peer/tests/perf/ || true
test_bench_hotstuff2_immediately:
	@GLOG=no go test -v ${JSONIFY} -timeout 12m -run Test_Hotstuff_Nodes_Immediately_Crash ./peer/tests/perf/ || true



lint:
	# Coding style static check.
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.60.1
	@go mod tidy
	golangci-lint run

vet:
	go vet ./...
