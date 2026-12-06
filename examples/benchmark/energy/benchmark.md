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
| swirl | 1 | 0.65 | 0 | 0.48 | 0 | 0.65 | 0.12 |
| swirl | 1 | 0.64 | 0 | -0.48 | 0 | 0.64 | -0.12 |
| linear | 0.65 | 0.48 | -0.21 | 0.18 | 0.21 | 0.48 | -0.48 |
| sinusoidal | 0.4 | 0.55 | 0 | 0 | 0 | 0.55 | 0.55 |

### Palette

| R | G | B |
| ---: | ---: | ---: |
| 0.08 | 0.16 | 0.48 |
| 0.1 | 0.38 | 0.88 |
| 0.32 | 0.72 | 1 |
| 0.24 | 0.91 | 0.8 |

## Results

| Threads | Active | Mean, ms | Speedup | Efficiency | PNG |
| ---: | ---: | ---: | ---: | ---: | --- |
| 1 | 1 | 387.246927 | 1.00 | 100.00% | [PNG](benchmark-1-threads.png) |
| 2 | 2 | 251.824189 | 1.54 | 76.89% | [PNG](benchmark-2-threads.png) |
| 4 | 4 | 212.096216 | 1.83 | 45.65% | [PNG](benchmark-4-threads.png) |
| 8 | 8 | 220.685938 | 1.75 | 21.93% | [PNG](benchmark-8-threads.png) |

### Individual measurements

- 1 workers: 415.726751ms, 407.655248ms, 379.194342ms, 378.175041ms, 355.483255ms
- 2 workers: 258.020473ms, 273.91285ms, 239.389825ms, 237.138587ms, 250.65921ms
- 4 workers: 207.525512ms, 227.875983ms, 200.341041ms, 227.411973ms, 197.326573ms
- 8 workers: 214.007307ms, 251.356788ms, 199.488804ms, 242.693465ms, 195.883328ms

Times are arithmetic means of full renders without warm-up or file I/O.
GC and GOMAXPROCS are unchanged.
