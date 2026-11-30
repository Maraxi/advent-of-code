from helpers import load, wrap, Direction, Point, Grid, l1
import re
import math
from collections import defaultdict, Counter, deque
from heapq import heappush, heappop
from functools import reduce
from itertools import zip_longest
import random
import numpy as np
import scipy.optimize as opt


def solution1():
    total = 0
    for line in lines:
        units = line.split(" ")
        target = reversed(units[0][1:-1])
        target = int("".join(map(lambda c: "0" if c == "." else "1", target)), 2)

        buttons = units[1:-1]
        buttons = list(map(lambda b: list(map(int, b[1:-1].split(","))), buttons))
        buttons = [sum((1 << x for x in button)) for button in buttons]

        state = (0, 0, -1)
        queue = [state]
        result = None

        while queue and result is None:
            current, pressed, last = queue.pop(0)
            for button_idx in range(last + 1, len(buttons)):
                button = buttons[button_idx]
                new_state = current ^ button
                if new_state == target:
                    result = pressed + 1
                    break
                queue.append([new_state, pressed + 1, button_idx])

        total += result
    return total


def solution2():
    total = 0
    enumerate
    for progress, line in enumerate(lines, start=1):
        units = line.split(" ")

        target = units[-1][1:-1].split(",")
        target = list(map(int, target))
        # print(target)

        buttons = map(lambda u: list(map(int, u[1:-1].split(","))), units[1:-1])
        buttons = [[1 if i in button else 0 for i in range(len(target))] for button in buttons]
        buttons = list(sorted(buttons, key=sum, reverse=True))

        # Define integer linear program
        c = np.array([1 for _ in buttons])
        A = np.array(buttons).T
        b_u = b_l = np.array(target)
        constraints = opt.LinearConstraint(A, b_l, b_u)
        integrality = np.ones_like(c)
        result = opt.milp(c=c, constraints=constraints, integrality=integrality)

        value = round(result.fun)
        # print(progress , value)
        total += value
    return total


@wrap
def main():
    yield solution1()
    yield solution2()


if __name__ == "__main__":
    lines = load()
    main()
