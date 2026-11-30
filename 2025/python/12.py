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
    likely = 0
    undecided = 0
    presents = lines[:-1]
    trees = lines[-1]
    # for p in presents:
    # print("\n".join(p))
    # print(trees)

    areas = ["".join(present).count("#") for present in presents]
    # print(areas)
    for tree in trees:
        dimension, counts = tree.split(": ")
        counts = [int(c) for c in counts.split(" ")]
        dimension = [int(d) for d in dimension.split("x")]
        # print(counts, dimension)
        treearea = dimension[0] * dimension[1]
        presentsarea = sum([e[0] * e[1] for e in zip(counts, areas)])
        # print(treearea, presentsarea)
        # print(treearea, presentsarea, treearea - presentsarea)
        if treearea > presentsarea:
            total += 1
            continue
            if (dimension[0] // 3) * (dimension[1] // 3) > sum(counts):
                total += 1
                continue
            c0, c1, c2, c3, c4, c5 = counts

            block1 = c1 + c3
            c4x3, block1 = divmod(block1, 2)

            c5x3 = min(c0, c5)
            c5 -= c5x3
            c0 -= c5x3
            c5x3 += c0 // 2
            c0 = c0 % 2

            remaining = c0 + c2 + c4 + c5 + block1
            if treearea > 9 * remaining + 12 * c4x3 + 15 * c5x3:
                likely += 1
                continue

            # print(treearea - presentsarea, counts)

            # print(treearea, presentsarea)
            undecided += 1

    # print(len(trees), "solved", total, "undecided", likely, undecided)
    return total + likely


def solution2():
    total = 0
    return total


@wrap
def main():
    global lines
    lines = load()
    yield solution1()
    yield solution2()


if __name__ == "__main__":
    main()
