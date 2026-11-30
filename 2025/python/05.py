from helpers import load, wrap, Direction, Point, Grid
import re
import math
from collections import defaultdict, Counter, deque
from heapq import heappush, heappop


def solution1():
    total = 0
    rang, items = lines
    ranges = []
    for ra in rang:
        l, r = ra.split("-")
        l, r = int(l), int(r)
        ranges.append(range(l, r + 1))
    for item in items:
        if any((int(item) in r for r in ranges)):
            total += 1
    return total


def solution2():
    total = 0
    rang, _ = lines
    queue = []
    for ra in rang:
        l, r = ra.split("-")
        l, r = int(l), int(r)
        queue.append((l, r + 1))
    queue = sorted(queue, reverse=True)

    ranges = [queue.pop()]
    while queue:
        item = queue.pop()
        other = ranges[-1]
        if item[0] >= other[1]:
            ranges.append(item)
        elif item[1] < other[1]:
            continue
        else:
            ranges.pop()
            ranges.append((other[0], item[1]))

    total = sum((r - l for l, r in ranges))
    return total


@wrap
def main():
    yield solution1()
    yield solution2()


if __name__ == "__main__":
    lines = load()
    main()
