from helpers import load, wrap, Direction, Point, Grid
import re
import math
from collections import defaultdict, Counter, deque
from heapq import heappush, heappop


def solution1():
    total = 0
    cur = 50
    for line in lines:
        inc = int(line[1:])
        if line[0] == "L":
            inc = -inc
        cur = (cur + inc) % 100
        if cur == 0:
            total += 1
    return total


def solution2():
    total = 0
    cur = 50
    for line in lines:
        inc = int(line[1:])
        hun, single = divmod(inc, 100)
        total += hun

        if line[0] == "L":
            if cur > 0 and single >= cur:
                total += 1
            cur = (cur - single) % 100
        else:
            if (cur + single) >= 100:
                total += 1
            cur = (cur + single) % 100
    return total


@wrap
def main():
    yield solution1()
    yield solution2()


if __name__ == "__main__":
    lines = load()
    main()
