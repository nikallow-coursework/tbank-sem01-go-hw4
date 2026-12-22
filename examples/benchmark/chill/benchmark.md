# Rendering benchmark

## Environment

- OS: linux
- Architecture: amd64
- Go version: go1.26.6
- CPUs: 12
- GOMAXPROCS: 12

## Configuration

- Resolution: 1920x1080
- Iterations: 5000000
- Seed: 5
- Gamma: 2.2
- Symmetry: 1
- Viewport half extent: 1.25
- Buffer budget: 1073741824 bytes
- Repeats: 5

### Transformations

| Variation | Weight | A | B | C | D | E | F |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| linear | 0.5 | 0.5 | -0.5 | -0.25 | 0.5 | 0.5 | 0.25 |
| linear | 0.5 | -0.5 | -0.5 | 0.25 | 0.5 | -0.5 | 0.25 |

### Palette

| R | G | B |
| ---: | ---: | ---: |
| 0.2 | 0.05 | 0.45 |
| 0.9 | 0.22 | 0.42 |
| 1 | 0.68 | 0.22 |
| 1 | 0.93 | 0.75 |

## Results

| Threads | Active | Mean, ms | Speedup | Efficiency | PNG |
| ---: | ---: | ---: | ---: | ---: | --- |
| 1 | 1 | 243.695655 | 1.00 | 100.00% | [PNG](benchmark-1-threads.png) |
| 2 | 2 | 136.795807 | 1.78 | 89.07% | [PNG](benchmark-2-threads.png) |
| 4 | 4 | 125.471739 | 1.94 | 48.56% | [PNG](benchmark-4-threads.png) |
| 8 | 8 | 173.605021 | 1.40 | 17.55% | [PNG](benchmark-8-threads.png) |

### Individual measurements

- 1 workers: 314.794568ms, 213.152185ms, 228.973999ms, 230.514266ms, 231.043257ms
- 2 workers: 131.828793ms, 168.102557ms, 125.893652ms, 126.676008ms, 131.478025ms
- 4 workers: 134.187301ms, 135.453233ms, 108.437876ms, 139.343823ms, 109.936464ms
- 8 workers: 189.765557ms, 193.48204ms, 169.800348ms, 182.456281ms, 132.520879ms

Times are arithmetic means of full renders without warm-up or file I/O.
GC and GOMAXPROCS are unchanged.
