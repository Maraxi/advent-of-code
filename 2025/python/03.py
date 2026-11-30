from helpers import load, wrap, Direction, Point, Grid
import re
import math
from collections import defaultdict, Counter, deque
from heapq import heappush, heappop


def solution1():
    total = 0

    for line in lines:
        lead = max(line[:-1])
        index = line.index(lead)
        other = max(line[index + 1 :])
        num = int(lead + other)
        total += num

    return total


def solution2():
    total = 0

    for line in lines:
        num = ""
        position = 0

        for j in range(-11, 1):
            digit = max(line[position : len(line) + j])
            num += digit
            position = line.index(digit, position) + 1

        total += int(num)

    return total


@wrap
def main():
    yield solution1()
    yield solution2()


if __name__ == "__main__":
    lines = load()
    main()
