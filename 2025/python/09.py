from helpers import load, wrap, Direction, Point, Grid, l1
import re
import math
from collections import defaultdict, Counter, deque
from heapq import heappush, heappop
from functools import reduce
from itertools import zip_longest
import random


def solution1():
    total = 0
    points = []
    for line in lines:
        x, y = line.split(",")
        points.append((int(x), int(y)))

    for i in range(len(points) - 1):
        p1 = points[i]
        for j in range(i + 1, len(points)):
            p2 = points[j]
            x = abs(p1[0] - p2[0]) + 1
            y = abs(p1[1] - p2[1]) + 1
            area = x * y
            total = max(total, area)
    return total


def solution2():
    total = 0
    allx = set()
    ally = set()

    points = []
    jumps = []
    for line in lines:
        x, y = map(int, line.split(","))
        allx.add(x)
        ally.add(y)
        if points:
            jumps.append(l1((x, y), points[-1]))
        points.append((x, y))

    best = jumps[0]
    for i in range(1, len(jumps)):
        if jumps[i] >= 35 * best:
            points = points[i:] + points[:i]
            break
        best = max(best, jumps[i])

    allx = list(sorted(allx))
    ally = list(sorted(ally))

    rows = ["." * len(allx) for _ in range(len(ally))]
    grid = Grid(rows)
    for i, point in enumerate(points):
        xnew = allx.index(point[0])
        ynew = ally.index(point[1])
        grid[(xnew, ynew)] = "#"  # str(i % 10)

    # print(grid)

    def check_free(xmin, xmax, ymin, ymax):
        for i in range(len(points)):
            [x1, y1] = points[i]
            [x2, y2] = points[(i + 1) % len(points)]
            if x1 == x2:
                # vertical
                y1, y2 = min(y1, y2), max(y1, y2)
                if xmin < x1 < xmax and y1 < ymax and y2 > ymin:
                    return False
            else:
                # horizontal
                x1, x2 = min(x1, x2), max(x1, x2)
                if ymin < y1 < ymax and x1 < xmax and x2 > xmin:
                    return False
        return True

    def update(p1, p2):
        xmin = min(p1[0], p2[0])
        xmax = max(p1[0], p2[0])
        ymin = min(p1[1], p2[1])
        ymax = max(p1[1], p2[1])
        x = xmax - xmin + 1
        y = ymax - ymin + 1
        area = x * y
        nonlocal total
        if area > total and check_free(xmin, xmax, ymin, ymax):
            nonlocal best
            total = area
            xm = allx.index(xmin)
            xM = allx.index(xmax)
            ym = ally.index(ymin)
            yM = ally.index(ymax)
            best = ((xm, ym), (xm, yM), (xM, ym), (xM, yM))

    best = None
    for i in range(len(points) - 1):
        if i == 4:
            break
        # print(i, len(points), total, end="\r")
        p1 = points[i]
        for j in range(i + 1, len(points)):
            p2 = points[j]
            update(p1, p2)

    for b in best:
        grid[b] = "@"
    # print(grid)

    return total


@wrap
def main():
    yield solution1()
    yield solution2()


if __name__ == "__main__":
    lines = load()
    main()
