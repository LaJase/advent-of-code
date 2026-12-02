# Advent of Code Solutions

This repository contains my solutions for Advent of Code challenges. Each folder corresponds to the respective year,
and each subfolder represents a specific day of the challenge.

## Repository Organization

```text
./
├── 2022/
├── 2023/
│ ├── puzzles/
│ │ ├── day01.txt
│ │ ├── day02.txt
│ │ ├── day03.txt
│ │ └── ...
│ │
│ ├── python/
│ │ ├── day01.py
│ │ ├── day02.py
│ │ ├── day03.py
│ │ └── ...
│ │
│ ├── go/
│ │ ├── days/
│ │ │ ├── day01/
│ │ │ │ ├── day01_example_1.txt
│ │ │ │ ├── main.go
│ │ │ │ ├── main_test.go
│ │ │ │ └── ...
│ │ │ └── ...
│ │ ├── pkg/
│ │ │ ├── executor.go
│ │ │ └── loader.go
│ │ ├── main.go
│ │ └── go.mod
├── 2025/               # same layout as 2026
├── 2026/
│ ├── puzzles/          # inputs (git-ignored)
│ │ ├── day01.txt
│ │ └── ...
│ ├── init.sh           # downloads the input of a day
│ └── go/
│   ├── days/
│   │ ├── day01/
│   │ │ ├── example.txt
│   │ │ ├── main.go
│   │ │ └── main_test.go
│   │ └── ...           # one folder per day, created with `task new`
│   ├── template/       # templates used by `task new`
│   ├── main.go         # registers each day (days not started are commented out)
│   └── go.mod
├── shared/go/          # Go code shared by 2025 and 2026
│   ├── cast/           # casting helpers
│   ├── input/          # input loading
│   ├── mathx/          # math helpers (Mod)
│   └── runner/         # command line (-day, -part, -example, -input)
├── Taskfile.yml        # shortcuts for the daily commands (https://taskfile.dev)
└── go.work             # Go workspace (2023/go + 2025/go + 2026/go + shared/go)
```

## Running the Python Solutions

### How to run a solution

- For each day, there is a `dayXX.py` file containing the code to solve the corresponding day's problem.
- The `./puzzles/dayXX.txt` files contain input data specific to the problem.

To run a particular solution, use the following command (make sure to have the corresponding language installed):

```bash
python 2023/python/dayXX.py ./puzzles/dayXX.txt
```

Each solution should print two lines - the answer for star 1 and the answer for star 2.

### Init script

The init.sh script, available for certain years, utilizes a Python script template that I prefer, ensuring a quicker
setup. To execute it, use the following command:

```bash
# For Day 1; having it on 2 digits aids in sorting file names
bash init.sh 01
```

This script is designed to streamline the preparation process and set up the initial structure for a new day's
solution. Adjust the day number accordingly.

## Running the Go solutions

### 2023

- For each day there is a folder `days/dayXX`, whose `main.go` contains the solution code.
- Example inputs are stored next to the code (`dayXX_example_1.txt`).

```bash
cd 2023/go
go run . -day XX -input path/to/input.txt
```

### 2025 and 2026

Since 2025, Advent of Code has 12 days. Each day lives in `YYYY/go/days/dayXX/`.

The daily commands are available through [Task](https://taskfile.dev), from the root of the repository.
`DAY` defaults to today's day of the month and `YEAR` to 2026; add `YEAR=2025` to work on 2025 (e.g. `task new YEAR=2025 DAY=1`).

```bash
task                # list the tasks
task new DAY=2      # create days/day02 from the template, register it in the runner, download the input
task input DAY=2    # only download the input
task ex DAY=2       # run on the example
task run DAY=2      # run on the real input
task test DAY=2     # run the day's tests (verbose, no cache)
task watch DAY=2    # rerun the tests on every save (needs entr)
task watch:ex DAY=2 # rerun the example on every save (needs entr)
task watch:run DAY=2 # rerun the real input on every save (needs entr)
task check          # gofmt + go vet + all the tests
```

Without Task:

```bash
bash 2026/init.sh 1            # download the input into 2026/puzzles/day01.txt (needs session-token.txt at the root)

cd 2026/go
go run . -day 1 -example       # run on days/day01/example.txt
go run . -day 1                # run on ../puzzles/day01.txt
go run . -day 1 -part 2        # only part 2
go test ./days/day01/          # tests on the example
```
