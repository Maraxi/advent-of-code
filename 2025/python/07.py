from helpers import load, wrap, Direction, Point, Grid
import re
import math
from collections import defaultdict, Counter, deque
from heapq import heappush, heappop
from functools import reduce
from itertools import zip_longest


def solution1():
    total = 0
    g = Grid(lines)
    current = {g.find("S")}
    after = set()
    while current or after:
        if not current:
            current = after
            after = set()
        c = current.pop()
        if c not in g:
            continue
        if g[c] == "^":
            after.add(c + (-1, 1))
            after.add(c + (1, 1))
            total += 1
        else:
            after.add(c + (0, 1))

    return total


def solution2():
    total = 1
    g = Grid(lines)
    after = {g.find("S"): 1}
    while after:
        current = after
        after = defaultdict(int)
        for c, n in current.items():
            if c not in g:
                break

            if g[c] == "^":
                after[c + (-1, 1)] += n
                after[c + (1, 1)] += n
            else:
                after[c + (0, 1)] += n
    total = sum(current.values())
    return total


@wrap
def main():
    yield solution1()
    yield solution2()


if __name__ == "__main__":
    lines = load()
    main()
