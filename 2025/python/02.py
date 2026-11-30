from helpers import load, wrap, Direction, Point, Grid
import re
import math
from collections import defaultdict, Counter, deque
from heapq import heappush, heappop


def solution1():
    total = 0
    ranges = lines.split(",")

    for rang in ranges:
        # print("\t", rang)
        l, r = rang.split("-")
        ld, rd = int(l), int(r)
        checker = range(ld, rd + 1)

        ll, rl = len(l), len(r)
        for size in range(ll, rl + 1):
            # print("size", size)
            if size % 2 == 1:
                continue

            half = size // 2
            least = 10 ** (half - 1)
            if ll == 2 * half:
                least = int(l[:half])
            most = 10**half - 1
            if rl == 2 * half:
                most = int(r[:half])
            # print(size, least, most)

            for number in range(least, most + 1):
                to_check = number * (10 ** (half) + 1)
                # print(to_check)
                if to_check in checker:
                    total += to_check
    return total


def solution2():
    total = 0
    ranges = lines.split(",")

    for rang in ranges:
        left, right = rang.split("-")
        ld, rd = int(left), int(right)
        checker = range(ld, rd + 1)
        found = []

        # print("\t", left, len(left), right, len(right))
        for repeat in [2, 3, 5, 7]:
            ll, rl = len(left), len(right)
            for size in range(ll, rl + 1):
                # print("size", size)
                if size % repeat != 0:
                    continue

                unit = size // repeat
                least = 10 ** (unit - 1)
                if ll == repeat * unit:
                    least = int(left[:unit])
                most = 10**unit - 1
                if rl == repeat * unit:
                    most = int(right[:unit])
                # print(size, repeat, unit, least, most)

                pattern = "0" * (unit - 1) + "1"
                pattern = int(repeat * pattern)
                for number in range(least, most + 1):
                    to_check = number * pattern
                    if to_check not in found and to_check in checker:
                        found.append(to_check)
                        # print(to_check)
                        total += to_check

    return total


@wrap
def main():
    yield solution1()
    yield solution2()


if __name__ == "__main__":
    lines = load()
    main()
