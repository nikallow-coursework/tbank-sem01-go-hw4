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
| polar | 1 | 0.65 | -0.18 | 0.35 | 0.18 | 0.65 | 0.45 |
| sinusoidal | 1 | 0.85 | 0.22 | -0.65 | -0.22 | 0.85 | -0.25 |
| heart | 0.8 | 0.6 | -0.2 | 0.55 | 0.2 | 0.6 | -0.35 |
| linear | 0.55 | 0.5 | 0.25 | 0 | -0.25 | 0.5 | 0.55 |

### Palette

| R | G | B |
| ---: | ---: | ---: |
| 0.9 | 0.04 | 1 |
| 0.05 | 0.88 | 1 |
| 0.65 | 1 | 0.05 |
| 1 | 0.15 | 0.28 |

## Results

| Threads | Active | Mean, ms | Speedup | Efficiency | PNG |
| ---: | ---: | ---: | ---: | ---: | --- |
| 1 | 1 | 505.397367 | 1.00 | 100.00% | [PNG](benchmark-1-threads.png) |
| 2 | 2 | 327.468224 | 1.54 | 77.17% | [PNG](benchmark-2-threads.png) |
| 4 | 4 | 309.792933 | 1.63 | 40.79% | [PNG](benchmark-4-threads.png) |
| 8 | 8 | 272.446613 | 1.86 | 23.19% | [PNG](benchmark-8-threads.png) |

### Individual measurements

- 1 workers: 575.757534ms, 491.984361ms, 476.972064ms, 508.303028ms, 473.969849ms
- 2 workers: 327.78619ms, 367.704003ms, 312.099759ms, 316.763968ms, 312.987201ms
- 4 workers: 363.805117ms, 336.823012ms, 294.858194ms, 295.030016ms, 258.448324ms
- 8 workers: 270.579735ms, 316.749842ms, 257.177444ms, 283.005486ms, 234.720556ms

Times are arithmetic means of full renders without warm-up or file I/O.
GC and GOMAXPROCS are unchanged.
