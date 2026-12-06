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
| linear | 1 | 0.3333333333333333 | 0 | -0.75 | 0 | 0.3333333333333333 | 0 |
| linear | 1 | 0.3333333333333333 | 0 | 0 | 0 | 0.3333333333333333 | 0.75 |
| linear | 1 | 0.3333333333333333 | 0 | 0.75 | 0 | 0.3333333333333333 | 0 |
| linear | 1 | 0.3333333333333333 | 0 | 0 | 0 | 0.3333333333333333 | -0.75 |
| linear | 1 | 0.3333333333333333 | 0 | 0 | 0 | 0.3333333333333333 | 0 |

### Palette

| R | G | B |
| ---: | ---: | ---: |
| 0.73 | 0.7 | 0.88 |
| 0.72 | 0.88 | 0.84 |
| 0.98 | 0.79 | 0.78 |
| 0.98 | 0.91 | 0.75 |

## Results

| Threads | Active | Mean, ms | Speedup | Efficiency | PNG |
| ---: | ---: | ---: | ---: | ---: | --- |
| 1 | 1 | 236.741046 | 1.00 | 100.00% | [PNG](benchmark-1-threads.png) |
| 2 | 2 | 140.744844 | 1.68 | 84.10% | [PNG](benchmark-2-threads.png) |
| 4 | 4 | 126.248689 | 1.88 | 46.88% | [PNG](benchmark-4-threads.png) |
| 8 | 8 | 164.120637 | 1.44 | 18.03% | [PNG](benchmark-8-threads.png) |

### Individual measurements

- 1 workers: 243.744153ms, 230.027814ms, 224.008065ms, 240.601987ms, 245.323213ms
- 2 workers: 135.120249ms, 150.652171ms, 128.423943ms, 159.702849ms, 129.825007ms
- 4 workers: 105.91013ms, 141.112938ms, 132.278224ms, 152.931492ms, 99.010663ms
- 8 workers: 143.776658ms, 216.040086ms, 144.41775ms, 194.142488ms, 122.226201ms

Times are arithmetic means of full renders without warm-up or file I/O.
GC and GOMAXPROCS are unchanged.
