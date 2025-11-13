# Performance Optimization Notes

## Current Bottleneck

Port scanning is **sequential per device** (device_info.go:30-43):
```go
for _, port := range ports {
    // One port at a time, 150ms timeout each
}
```

**Impact:**
- 100 ports × 150ms = 15 seconds per device (worst case)
- Current scan time: ~40 seconds

## Main Optimization: Parallelize Port Scanning

**Change:**
```go
// Scan all 100 ports concurrently per device
// Use goroutines + semaphore for port scanning
```

**Expected improvement:**
- 40 seconds → 5-10 seconds (~5-8x faster)

**Implementation:**
- Add semaphore for port concurrency (similar to device enrichment)
- Launch all port checks in parallel per device
- Wait for all to complete before returning

## Secondary Optimizations

1. **Reduce timeout:** 150ms → 100ms (LAN responses are typically <10ms)
2. **Remove PortScanDelay:** 10ms delay not needed with parallelization
3. **Increase device concurrency:** 50 → 100-200 concurrent devices

## Trade-offs

- **File descriptor limits:** ~1024 default (monitor with `ulimit -n`)
- **Network saturation:** Too aggressive on slow networks
- **Short timeouts:** Might miss slower devices

## Next Steps

Test parallelized `ScanPorts()` with benchmarks to measure real-world impact.
