from helpers import load, wrap, Direction, Point, Grid
import re
import math
from collections import defaultdict, Counter, deque
from heapq import heappush, heappop
from functools import reduce
from itertools import zip_longest


def l2(p1, p2):
    return (p1[0] - p2[0]) ** 2 + (p1[1] - p2[1]) ** 2 + (p1[2] - p2[2]) ** 2


def solution1():
    total = 0
    points = [tuple(map(int, line.split(","))) for line in lines]

    heap = []
    for i in range(0, len(points) - 1):
        for j in range(i + 1, len(points)):
            dist = l2(points[i], points[j])
            item = (dist, i, j)
            heappush(heap, item)

    components = {i: [i] for i in range(len(points))}

    target = 10 if len(points) < 25 else 1000
    connections = 0
    while connections < target:
        item = heappop(heap)
        c1 = components[item[1]]
        c2 = components[item[2]]
        connections += 1
        if c1 == c2:
            continue
        c1.extend(c2)
        for p in c2:
            components[p] = c1
    myset = set(map(tuple, components.values()))
    result = list(sorted(map(len, myset)))

    return result[-3] * result[-2] * result[-1]


def solution2():
    total = 0
    points = [tuple(map(int, line.split(","))) for line in lines]

    heap = []
    for i in range(0, len(points) - 1):
        for j in range(i + 1, len(points)):
            dist = l2(points[i], points[j])
            item = (dist, i, j)
            heappush(heap, item)

    components = {i: [i] for i in range(len(points))}

    connections = 0
    while connections < len(points) - 1:
        item = heappop(heap)
        c1 = components[item[1]]
        c2 = components[item[2]]
        if c1 == c2:
            continue
        connections += 1
        if connections == len(points) - 1:
            return points[item[1]][0] * points[item[2]][0]
        c1.extend(c2)
        for p in c2:
            components[p] = c1
    return 0


@wrap
def main():
    yield solution1()
    yield solution2()


if __name__ == "__main__":
    lines = load()
    main()
