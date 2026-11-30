from helpers import load, wrap, Direction, Point, Grid
import re
import math
from collections import defaultdict, Counter, deque
from heapq import heappush, heappop
from functools import reduce
from itertools import zip_longest
from datetime import datetime


def l2(p1, p2):
    return (p1[0] - p2[0]) ** 2 + (p1[1] - p2[1]) ** 2 + (p1[2] - p2[2]) ** 2


def solution():
    start = datetime.now()
    points = [tuple(map(int, line.split(","))) for line in lines]
    print(datetime.now() - start, "points")

    components = [1 for _ in range(len(points))]

    def component(index):
        pos = index
        while True:
            ele = components[pos]
            match ele:
                case int():
                    return pos, ele
                case (x,):
                    pos = x

    heap = []
    for i in range(0, len(points) - 1):
        for j in range(i + 1, len(points)):
            dist = l2(points[i], points[j])
            item = (dist, i, j)
            heappush(heap, item)
    print(datetime.now() - start, "heap")

    def solution1():
        res = (c for c in components if isinstance(c, int))
        res = sorted(res, reverse=True)[:3]
        return res[0] * res[1] * res[2]

    for connection in range(len(heap)):
        if connection == 1000:
            yield solution1()

        _, i, j = heappop(heap)
        c1, n1 = component(i)
        c2, n2 = component(j)

        if c1 == c2:
            continue

        total = n1 + n2
        if total == len(points):
            yield points[i][0] * points[j][0]

        components[c2] = (c1,)
        components[c1] = total


@wrap
def main():
    yield from solution()


if __name__ == "__main__":
    lines = load()
    main()
