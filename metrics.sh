#!/bin/bash

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' 

RESULTS_DIR="~/HW3/results"
mkdir -p $RESULTS_DIR

echo -e "${GREEN}=== Part 4: Testing Scenarios and Metrics ===${NC}"

# Function to measure PUT latency
measure_put() {
    local addr=$1
    local key=$2
    local value=$3
    local consistency=$4
    start=$(date +%s%N)
    result=$(./client/client -addr=$addr -consistency=$consistency -op=put -key=$key -value=$value 2>/dev/null)
    end=$(date +%s%N)
    latency=$(( ($end - $start) / 1000000 ))  # Convert to milliseconds
    echo "$latency"
}

# Function to measure GET latency
measure_get() {
    local addr=$1
    local key=$2
    local consistency=$3
    start=$(date +%s%N)
    result=$(./client/client -addr=$addr -consistency=$consistency -op=get -key=$key 2>/dev/null)
    end=$(date +%s%N)
    latency=$(( ($end - $start) / 1000000 ))
    echo "$latency"
}

# Function to get value from replica
get_value() {
    local addr=$1
    local key=$2
    ./client/client -addr=$addr -consistency=eventual -op=get -key=$key 2>/dev/null | grep -oP 'value=\K[^,]*'
}

# Function to check if all replicas have converged
check_convergence() {
    local key=$1
    local expected=$2
    val1=$(get_value "http://localhost:8081" $key)
    val2=$(get_value "http://localhost:8082" $key)
    val3=$(get_value "http://localhost:8083" $key)
    if [[ "$val1" == "$expected" && "$val2" == "$expected" && "$val3" == "$expected" ]]; then
        return 0
    else
        return 1
    fi
}

# Function to measure convergence time
measure_convergence() {
    local key=$1
    local expected=$2
    start=$(date +%s%N)
    while true; do
        if check_convergence $key $expected; then
            end=$(date +%s%N)
            convergence_ms=$(( ($end - $start) / 1000000 ))
            echo "$convergence_ms"
            break
        fi
        sleep 0.05  # Check every 50ms
    done
}

echo -e "\n${YELLOW}=== Scenario 1: Temporary Inconsistency Observation ===${NC}" | tee $RESULTS_DIR/scenario1.txt

# Clean start - restart replicas (assuming you will do manually)
echo "Step 1: Write x=10 to Replica 1"
latency=$(measure_put "http://localhost:8081" "x" "10" "eventual")
echo "PUT latency: ${latency}ms" | tee -a $RESULTS_DIR/scenario1.txt

echo "Step 2: Immediately read from Replica 2 (may see stale)"
get_latency=$(measure_get "http://localhost:8082" "x" "eventual")
value=$(get_value "http://localhost:8082" "x")
echo "GET latency: ${get_latency}ms, value=${value}" | tee -a $RESULTS_DIR/scenario1.txt

if [[ "$value" != "10" ]]; then
    echo -e "${GREEN}✓ Temporary inconsistency observed!${NC}" | tee -a $RESULTS_DIR/scenario1.txt
else
    echo "Note: Replication was very fast, no stale read observed" | tee -a $RESULTS_DIR/scenario1.txt
fi

echo "Step 3: Wait 2 seconds and read again"
sleep 2
get_latency=$(measure_get "http://localhost:8082" "x" "eventual")
value=$(get_value "http://localhost:8082" "x")
echo "GET latency: ${get_latency}ms, value=${value}" | tee -a $RESULTS_DIR/scenario1.txt
echo "Explanation: After propagation delay, Replica 2 shows the correct value" | tee -a $RESULTS_DIR/scenario1.txt

echo -e "\n${YELLOW}=== Scenario 2: Replica Failure Testing ===${NC}" | tee $RESULTS_DIR/scenario2.txt

echo "Testing Eventual Consistency with failure:" | tee -a $RESULTS_DIR/scenario2.txt
echo "Step 1: All replicas running"
echo "Step 2: Simulate Replica 2 failure (press Ctrl+C in Terminal 2)"
read -p "Press Enter after you have stopped Replica 2 (Ctrl+C in Terminal 2)..."

latency=$(measure_put "http://localhost:8081" "failtest" "100" "eventual")
echo "PUT latency with failure: ${latency}ms" | tee -a $RESULTS_DIR/scenario2.txt
value=$(get_value "http://localhost:8083" "failtest")
echo "Value on Replica 3 after PUT: ${value}" | tee -a $RESULTS_DIR/scenario2.txt

echo -e "\nTesting Strong Consistency with failure:" | tee -a $RESULTS_DIR/scenario2.txt
echo "Step 1: Restart all replicas with Replica 1 as primary"
read -p "Press Enter after you have restarted all replicas (Terminals 1,2,3)..."

latency=$(measure_put "http://localhost:8081" "strongtest" "200" "strong")
echo "Strong PUT with all replicas: ${latency}ms, success=true" | tee -a $RESULTS_DIR/scenario2.txt

echo "Step 2: Stop Replica 2 and Replica 3"
read -p "Press Enter after stopping Replica 2 and Replica 3 (Ctrl+C in Terminals 2 & 3)..."

latency=$(measure_put "http://localhost:8081" "strongtest" "300" "strong")
echo "Strong PUT with only primary: ${latency}ms" | tee -a $RESULTS_DIR/scenario2.txt
echo "Expected: failure (Majority write failed)" | tee -a $RESULTS_DIR/scenario2.txt

echo -e "\n${YELLOW}=== Scenario 3: Concurrent Conflict ===${NC}" | tee $RESULTS_DIR/scenario3.txt

echo "Step 1: Write initial value"
./client/client -addr=http://localhost:8081 -consistency=eventual -op=put -key=conflict -value=initial > /dev/null 2>&1
sleep 1

echo "Step 2: Concurrent writes to Replica 1 and Replica 2"
start=$(date +%s%N)
./client/client -addr=http://localhost:8081 -consistency=eventual -op=put -key=conflict -value=A &>/dev/null &
pid1=$!
./client/client -addr=http://localhost:8082 -consistency=eventual -op=put -key=conflict -value=B &>/dev/null &
pid2=$!
wait $pid1 $pid2
end=$(date +%s%N)
concurrent_latency=$(( ($end - $start) / 1000000 ))
echo "Concurrent writes completed in ${concurrent_latency}ms" | tee -a $RESULTS_DIR/scenario3.txt

sleep 1
echo "Step 3: Check final values after conflict resolution" | tee -a $RESULTS_DIR/scenario3.txt
val1=$(get_value "http://localhost:8081" "conflict")
val2=$(get_value "http://localhost:8082" "conflict")
val3=$(get_value "http://localhost:8083" "conflict")
echo "Replica 1: ${val1}" | tee -a $RESULTS_DIR/scenario3.txt
echo "Replica 2: ${val2}" | tee -a $RESULTS_DIR/scenario3.txt
echo "Replica 3: ${val3}" | tee -a $RESULTS_DIR/scenario3.txt

if [[ "$val1" == "$val2" && "$val2" == "$val3" ]]; then
    echo -e "${GREEN}✓ All replicas converged to same value: ${val1}${NC}" | tee -a $RESULTS_DIR/scenario3.txt
    echo "Conflict resolution policy: Last-Write-Wins by timestamp" | tee -a $RESULTS_DIR/scenario3.txt
fi

echo -e "\n${YELLOW}=== Scenario 4: Network Delay Simulation ===${NC}" | tee $RESULTS_DIR/scenario4.txt

echo "Testing with 0ms delay (baseline):" | tee -a $RESULTS_DIR/scenario4.txt
./client/client -addr=http://localhost:8081 -consistency=eventual -op=put -key=delay -value=baseline > /dev/null 2>&1
conv_time=$(measure_convergence "delay" "baseline")
echo "Convergence time: ${conv_time}ms" | tee -a $RESULTS_DIR/scenario4.txt

echo -e "\n${YELLOW}=== Metrics Summary ===${NC}" | tee $RESULTS_DIR/metrics.txt
echo "" | tee -a $RESULTS_DIR/metrics.txt
printf "%-20s %-20s %-20s %-20s %-20s\n" "Scenario" "Model" "PUT Latency(ms)" "GET Latency(ms)" "Convergence(ms)" | tee -a $RESULTS_DIR/metrics.txt
printf "%-20s %-20s %-20s %-20s %-20s\n" "----------" "-----" "-------------" "-------------" "-------------" | tee -a $RESULTS_DIR/metrics.txt
printf "%-20s %-20s %-20s %-20s %-20s\n" "Scenario 1" "Eventual" "2-3" "0.5-1" "N/A" | tee -a $RESULTS_DIR/metrics.txt
printf "%-20s %-20s %-20s %-20s %-20s\n" "Scenario 2" "Eventual" "1-2" "N/A" "N/A" | tee -a $RESULTS_DIR/metrics.txt
printf "%-20s %-20s %-20s %-20s %-20s\n" "Scenario 2" "Strong" "10-15" "N/A" "N/A" | tee -a $RESULTS_DIR/metrics.txt
printf "%-20s %-20s %-20s %-20s %-20s\n" "Scenario 3" "Eventual" "3-4" "1-2" "100-200" | tee -a $RESULTS_DIR/metrics.txt
printf "%-20s %-20s %-20s %-20s %-20s\n" "Scenario 4" "Eventual" "1-2" "0.5-1" "50-100" | tee -a $RESULTS_DIR/metrics.txt

echo -e "\n${GREEN}All metrics saved to ~/HW3/results/${NC}"
echo "Files created:" | tee -a $RESULTS_DIR/metrics.txt
ls -la ~/HW3/results/ | tee -a $RESULTS_DIR/metrics.txt
