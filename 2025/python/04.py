from helpers import load, wrap, Direction, Point, Grid
import re
import math
from collections import defaultdict, Counter, deque
from heapq import heappush, heappop


def solution1():
    total = 0
    g = Grid(lines)
    rolls = g.find_all("@")
    for roll in rolls:
        adv = 0
        for dir in [
            (-1, -1),
            (-1, 0),
            (-1, 1),
            (0, 1),
            (1, 1),
            (1, 0),
            (1, -1),
            (0, -1),
        ]:
            pos = roll + dir
            if pos in g and g[pos] == "@":
                adv += 1
        if adv < 4:
            total += 1
    return total

    for line in lines:
        lead = max(line[:-1])
        index = line.index(lead)
        other = max(line[index + 1 :])
        num = int(lead + other)
        total += num

    return total


def solution2():
    total = 0
    g = Grid(lines)
    # put them in a queue instead
    changed = True
    while changed:
        changed = False
        rolls = g.find_all("@")
        for roll in rolls:
            adv = 0
            for dir in [
                (-1, -1),
                (-1, 0),
                (-1, 1),
                (0, 1),
                (1, 1),
                (1, 0),
                (1, -1),
                (0, -1),
            ]:
                pos = roll + dir
                if pos in g and g[pos] == "@":
                    adv += 1
            if adv < 4:
                total += 1
                changed = True
                g[roll] = "."
    return total

    for line in lines:
        lead = max(line[:-1])
        index = line.index(lead)
        other = max(line[index + 1 :])
        num = int(lead + other)
        total += num

    return total


@wrap
def main():
    yield solution1()
    yield solution2()


if __name__ == "__main__":
    lines = load()
    main()
