# 🎄 Advent of Code 2025 🎄

## Collected Stars 0/24 ⭐

| Day                                            | Go                               |
| ---------------------------------------------- | -------------------------------- |
| [Day 1](https://adventofcode.com/2025/day/1)   | [🌟 🌟](./go/days/day01/main.go) |
| [Day 2](https://adventofcode.com/2025/day/2)   |                                  |
| [Day 3](https://adventofcode.com/2025/day/3)   |                                  |
| [Day 4](https://adventofcode.com/2025/day/4)   |                                  |
| [Day 5](https://adventofcode.com/2025/day/5)   |                                  |
| [Day 6](https://adventofcode.com/2025/day/6)   |                                  |
| [Day 7](https://adventofcode.com/2025/day/7)   |                                  |
| [Day 8](https://adventofcode.com/2025/day/8)   |                                  |
| [Day 9](https://adventofcode.com/2025/day/9)   |                                  |
| [Day 10](https://adventofcode.com/2025/day/10) |                                  |
| [Day 11](https://adventofcode.com/2025/day/11) |                                  |
| [Day 12](https://adventofcode.com/2025/day/12) |                                  |

## Usage

With [Task](https://taskfile.dev), from the root of the repository (`DAY` defaults to today):

```bash
task new DAY=2      # create the day from the template, register it, download the input
task watch DAY=2    # rerun the tests on every save
task watch:ex DAY=2 # rerun the example on every save
task watch:run DAY=2 # rerun the real input on every save
task run DAY=2      # run on the real input
task check          # before committing
```

Without Task:

```bash
bash init.sh 1                 # download the input into puzzles/day01.txt (needs ../session-token.txt)

cd go
go run . -day 1 -example       # run on days/day01/example.txt
go run . -day 1                # run on ../puzzles/day01.txt
go run . -day 1 -part 2        # only part 2
go test ./days/day01/          # tests on the example
```
