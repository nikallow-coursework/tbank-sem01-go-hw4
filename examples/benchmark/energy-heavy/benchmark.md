# Rendering benchmark

## Environment

- OS: linux
- Architecture: amd64
- Go version: go1.26.6
- CPUs: 12
- GOMAXPROCS: 12

## Configuration

- Resolution: 1920x1080
- Iterations: 25000000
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
| 1 | 1 | 1802.989210 | 1.00 | 100.00% | [PNG](benchmark-1-threads.png) |
| 2 | 2 | 1262.674399 | 1.43 | 71.40% | [PNG](benchmark-2-threads.png) |
| 4 | 4 | 742.778030 | 2.43 | 60.68% | [PNG](benchmark-4-threads.png) |
| 8 | 8 | 618.012569 | 2.92 | 36.47% | [PNG](benchmark-8-threads.png) |

### Individual measurements

- 1 workers: 1.859691s, 1.584189313s, 1.705689182s, 2.19470373s, 1.670672823s
- 2 workers: 1.138216231s, 1.115557045s, 1.258150707s, 1.39616029s, 1.405287722s
- 4 workers: 753.894833ms, 751.896729ms, 739.12531ms, 755.392789ms, 713.580488ms
- 8 workers: 687.482699ms, 642.576981ms, 559.072001ms, 632.536899ms, 568.394267ms

Times are arithmetic means of full renders without warm-up or file I/O.
GC and GOMAXPROCS are unchanged.
