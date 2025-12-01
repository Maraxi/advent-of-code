# Advent of Code 2025

## Setup
To run the code install `zig` in a version compatible with `0.15.2`.

Alternatively install the `nix` package manager and `direnv`.<br>
Then run `direnv allow` in this directory to allow the `.envrc` file to be activated as soon as you `cd` into this directory.<br>
`zig` will then be installed automatically from the declaration in the folder `nix`.

## File layout
The sample input from the task description is put into a file `input/xx.sample`. `xx` is the current day.<br>
The proper task input is downloaded with the `download` script from the repo root and placed into `input/xx.input`.<br>
The code file is placed under `src/xx.zig`

## Running the code
Use `zig run src/xx.zig` to compile and execute the script.<br>
Use `zig test src/xx.zig` to test the script by running it against the `xx.sample` input.
