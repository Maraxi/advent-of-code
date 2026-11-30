from helpers import load, wrap, Direction, Point, Grid
import re
import math
from collections import defaultdict, Counter, deque
from heapq import heappush, heappop
from functools import reduce
from itertools import zip_longest


def solution1():
    total = 0
    striped = map(lambda line: [entry for entry in line.split(" ") if entry], lines)
    transposed = zip(*striped)
    for line in transposed:
        if line[-1] == "+":
            op = int.__add__
            initial = 0
        elif line[-1] == "*":
            op = int.__mul__
            initial = 1

        result = reduce(op, map(int, line[:-1]), initial)
        total += result

    return total


def solution2():
    total = 0
    transposed = zip_longest(*lines, fillvalue=" ")
    joined = ["".join(line).strip() for line in transposed]

    tasks = "\n".join(joined).split("\n\n")
    for task in tasks:
        rows = task.split("\n")
        op = rows[0][-1]
        rows[0] = rows[0][:-1].strip()

        if op[-1] == "+":
            op = int.__add__
            initial = 0
        elif op[-1] == "*":
            op = int.__mul__
            initial = 1

        result = reduce(op, map(int, rows), initial)
        # print(result)
        total += result

    return total


@wrap
def main():
    yield solution1()
    yield solution2()


if __name__ == "__main__":
    lines = load()
    main()
