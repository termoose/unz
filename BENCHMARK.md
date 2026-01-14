# Benchmark Results

Comparison of Go implementations vs system commands for gzip decompression and tar extraction.

## Environment

- **OS:** Linux 5.15.0-136-generic
- **Architecture:** amd64
- **CPU:** QEMU Virtual CPU version 2.5+
- **Go version:** 1.22+

## Running Benchmarks

```bash
# Run all benchmarks
go test -bench=. -benchmem ./internal/benchmark/

# Run specific benchmark
go test -bench=BenchmarkGunzip -benchmem ./internal/benchmark/
```

## Results

### Gzip Decompression

| Size | Go (MB/s) | System gzip (MB/s) | Speedup |
|------|-----------|-------------------|---------|
| 1 MB | 1,432 | 275 | **5.2x** |
| 10 MB | 1,442 | 312 | **4.6x** |
| 100 MB | 1,441 | 320 | **4.5x** |

The Go implementation is consistently 4-5x faster than shelling out to the system `gzip -d` command. This is primarily due to:
- No process startup overhead
- No shell/exec overhead
- In-process memory operations

### Tar Extraction

| Size | Files | Go (MB/s) | System tar (MB/s) | Speedup |
|------|-------|-----------|-------------------|---------|
| 1 MB | 10 | 1,054 | 493 | **2.1x** |
| 10 MB | 100 | 82 | 899 | 0.09x |
| 100 MB | 1,000 | 30 | 993 | 0.03x |

For tar extraction:
- Go wins on small archives (fewer files, less I/O)
- System tar wins on large archives due to more efficient file I/O and lower memory overhead

### Combined Tar.gz Extraction

| Size | Files | Go (MB/s) | System tar -xz (MB/s) | Speedup |
|------|-------|-----------|----------------------|---------|
| 1 MB | 10 | 587 | 197 | **3.0x** |
| 10 MB | 100 | 63 | 293 | 0.21x |
| 100 MB | 1,000 | 88 | 314 | 0.28x |

The combined tar.gz results reflect both decompression and extraction performance.

## Memory Usage

| Benchmark | Go (B/op) | Go (allocs/op) |
|-----------|-----------|----------------|
| Gunzip 1MB | 41,259 | 6 |
| Gunzip 100MB | 41,933 | 6 |
| Tar 1MB | 1,424,058 | 266 |
| Tar 100MB | 36,581,184 | 20,088 |

The gzip decompression has very low and constant memory usage. Tar extraction memory scales with the number of files due to path processing and file handle operations.

## Raw Output

```
BenchmarkGunzip_Go_1MB-16          	    1606	    732548 ns/op	1431.41 MB/s	   41259 B/op	       6 allocs/op
BenchmarkGunzip_Go_10MB-16         	     164	   7271793 ns/op	1441.98 MB/s	   41296 B/op	       6 allocs/op
BenchmarkGunzip_Go_100MB-16        	      15	  72762977 ns/op	1441.08 MB/s	   41933 B/op	       6 allocs/op
BenchmarkGunzip_System_1MB-16      	     314	   3815708 ns/op	 274.81 MB/s	   11778 B/op	      75 allocs/op
BenchmarkGunzip_System_10MB-16     	      34	  33596504 ns/op	 312.11 MB/s	   12039 B/op	      75 allocs/op
BenchmarkGunzip_System_100MB-16    	       4	 327852263 ns/op	 319.83 MB/s	   16210 B/op	      77 allocs/op
BenchmarkTar_Go_1MB-16             	    1129	    994443 ns/op	1054.44 MB/s	 1424058 B/op	     266 allocs/op
BenchmarkTar_Go_10MB-16            	      10	 127383217 ns/op	  82.32 MB/s	 5246203 B/op	    2073 allocs/op
BenchmarkTar_Go_100MB-16           	       1	3537260335 ns/op	  29.64 MB/s	36581184 B/op	   20088 allocs/op
BenchmarkTar_System_1MB-16         	     565	   2126185 ns/op	 493.17 MB/s	   12590 B/op	     109 allocs/op
BenchmarkTar_System_10MB-16        	      86	  11666155 ns/op	 898.82 MB/s	   12801 B/op	     109 allocs/op
BenchmarkTar_System_100MB-16       	      10	 105647403 ns/op	 992.52 MB/s	   15204 B/op	     110 allocs/op
BenchmarkTarGz_Go_1MB-16           	     658	   1787259 ns/op	 586.70 MB/s	 1435003 B/op	     280 allocs/op
BenchmarkTarGz_Go_10MB-16          	       9	 167095622 ns/op	  62.75 MB/s	 5636565 B/op	    2116 allocs/op
BenchmarkTarGz_Go_100MB-16         	       1	1194823496 ns/op	  87.76 MB/s	35587072 B/op	   20315 allocs/op
BenchmarkTarGz_System_1MB-16       	     232	   5332003 ns/op	 196.66 MB/s	   12612 B/op	     109 allocs/op
BenchmarkTarGz_System_10MB-16      	      31	  35751763 ns/op	 293.29 MB/s	   13363 B/op	     109 allocs/op
BenchmarkTarGz_System_100MB-16     	       3	 333506719 ns/op	 314.41 MB/s	   18754 B/op	     111 allocs/op
```

## Conclusions

1. **Gzip decompression**: The Go implementation significantly outperforms system commands for all file sizes due to eliminated process overhead.

2. **Tar extraction**: Performance depends on archive size:
   - Small archives (< 1MB): Go is faster
   - Large archives (> 10MB): System tar is faster due to optimized file I/O

3. **Use case guidance**:
   - For streaming/piping operations: Go implementation is preferred
   - For extracting very large archives to disk: Consider the tradeoff between startup time and extraction speed
