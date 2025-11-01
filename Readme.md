```bash
─ go test -bench=. -benchmem                                                                                                                                  ─╯
goos: darwin
goarch: arm64
pkg: github.com/sujalshah-bit/stringsBench
cpu: Apple M4 Pro
BenchmarkReuseStreamHash/short_23-12            141052071                8.528 ns/op           0 B/op          0 allocs/op
BenchmarkReuseStreamHash/medium_83-12           89869686                13.39 ns/op            0 B/op          0 allocs/op
BenchmarkReuseStreamHash/long_83-12             88518422                13.49 ns/op            0 B/op          0 allocs/op
BenchmarkReuseStreamHash/xlong_134-12           88209349                13.78 ns/op            0 B/op          0 allocs/op
BenchmarkReuseStreamHashParallel/short_23-12            1000000000               0.9638 ns/op          0 B/op          0 allocs/op
BenchmarkReuseStreamHashParallel/medium_83-12           749779166                1.567 ns/op           0 B/op          0 allocs/op
BenchmarkReuseStreamHashParallel/long_83-12             751740160                1.584 ns/op           0 B/op          0 allocs/op
BenchmarkReuseStreamHashParallel/xlong_134-12           738321447                1.638 ns/op           0 B/op          0 allocs/op
BenchmarkPerCallStreamHash/short_23-12                  54765448                19.23 ns/op           80 B/op          1 allocs/op
BenchmarkPerCallStreamHash/medium_83-12                 48606200                24.23 ns/op           80 B/op          1 allocs/op
BenchmarkPerCallStreamHash/long_83-12                   48009440                24.16 ns/op           80 B/op          1 allocs/op
BenchmarkPerCallStreamHash/xlong_134-12                 48551545                24.07 ns/op           80 B/op          1 allocs/op
BenchmarkPerCallStreamHashParallel/short_23-12          58326396                21.22 ns/op           80 B/op          1 allocs/op
BenchmarkPerCallStreamHashParallel/medium_83-12         53006556                22.67 ns/op           80 B/op          1 allocs/op
BenchmarkPerCallStreamHashParallel/long_83-12           53249121                22.78 ns/op           80 B/op          1 allocs/op
BenchmarkPerCallStreamHashParallel/xlong_134-12         53264286                22.59 ns/op           80 B/op          1 allocs/op
BenchmarkUnsafeHash/short_23-12                         377925675                3.171 ns/op           0 B/op          0 allocs/op
BenchmarkUnsafeHash/medium_83-12                        165596241                7.239 ns/op           0 B/op          0 allocs/op
BenchmarkUnsafeHash/long_83-12                          165220309                7.232 ns/op           0 B/op          0 allocs/op
BenchmarkUnsafeHash/xlong_134-12                        145038117                8.219 ns/op           0 B/op          0 allocs/op
BenchmarkUnsafeHashParallel/short_23-12                 1000000000               0.3784 ns/op          0 B/op          0 allocs/op
BenchmarkUnsafeHashParallel/medium_83-12                1000000000               0.8714 ns/op          0 B/op          0 allocs/op
BenchmarkUnsafeHashParallel/long_83-12                  1000000000               0.8661 ns/op          0 B/op          0 allocs/op
BenchmarkUnsafeHashParallel/xlong_134-12                1000000000               0.9642 ns/op          0 B/op          0 allocs/op
BenchmarkSafeHash/short_23-12                           239162154                4.997 ns/op           0 B/op          0 allocs/op
BenchmarkSafeHash/medium_83-12                          51288351                22.53 ns/op           96 B/op          1 allocs/op
BenchmarkSafeHash/long_83-12                            52055091                22.52 ns/op           96 B/op          1 allocs/op
BenchmarkSafeHash/xlong_134-12                          45136182                26.46 ns/op          144 B/op          1 allocs/op
BenchmarkSafeHashParallel/short_23-12                   1000000000               0.5521 ns/op          0 B/op          0 allocs/op
BenchmarkSafeHashParallel/medium_83-12                  48913707                25.25 ns/op           96 B/op          1 allocs/op
BenchmarkSafeHashParallel/long_83-12                    48668461                25.03 ns/op           96 B/op          1 allocs/op
BenchmarkSafeHashParallel/xlong_134-12                  32807277                37.17 ns/op          144 B/op          1 allocs/op
PASS
ok      github.com/sujalshah-bit/stringsBench   41.193s
```

## Performance Comparison (ns/op)

### Single-threaded Performance
| String Length | ReuseStream | PerCallStream | UnsafeHash | SafeHash |
|---------------|-------------|---------------|------------|----------|
| **short (23)**  | 8.53 ns     | 19.23 ns      | 3.17 ns    | 5.00 ns  |
| **medium (83)** | 13.39 ns    | 24.23 ns      | 7.24 ns    | 22.53 ns |
| **long (83)**   | 13.49 ns    | 24.16 ns      | 7.23 ns    | 22.52 ns |
| **xlong (134)** | 13.78 ns    | 24.07 ns      | 8.22 ns    | 26.46 ns |

### Parallel Performance (using all cores)
| String Length | ReuseStream | PerCallStream | UnsafeHash | SafeHash |
|---------------|-------------|---------------|------------|----------|
| **short (23)**  | 0.96 ns     | 21.22 ns      | 0.38 ns    | 0.55 ns  |
| **medium (83)** | 1.57 ns     | 22.67 ns      | 0.87 ns    | 25.25 ns |
| **long (83)**   | 1.58 ns     | 22.78 ns      | 0.87 ns    | 25.03 ns |
| **xlong (134)** | 1.64 ns     | 22.59 ns      | 0.96 ns    | 37.17 ns |

## Key Insights:

1. **Fastest Overall**: UnsafeHash Parallel (0.38-0.96 ns)
2. **Most Consistent**: ReuseStream (good single & parallel performance)
3. **Memory Efficient**: ReuseStream & UnsafeHash (0 B/op, 0 allocs/op)
4. **Parallel Scaling**: ReuseStream and UnsafeHash benefit massively from parallelism
5. **Performance Issues**: 
   - PerCallStream has high allocation cost (80 B/op, 1 alloc/op)
   - SafeHash has variable memory usage (96-144 B/op)
   - Some SafeHash parallel benchmarks don't scale well
