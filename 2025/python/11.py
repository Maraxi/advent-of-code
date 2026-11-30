from helpers import load, wrap, Direction, Point, Grid, l1
import re
import math
from collections import defaultdict, Counter, deque
from heapq import heappush, heappop
from functools import reduce
from itertools import zip_longest
import random
import networkx as nx
import matplotlib
import matplotlib.pyplot


def solution1():
    edges = dict()
    for line in lines:
        head, rest = line.split(": ")
        outputs = rest.split(" ")
        edges[head] = outputs

    G = nx.DiGraph()
    for item in edges.items():
        for output in item[1]:
            G.add_edge(item[0], output)
    return len(list(nx.all_simple_paths(G, "you", "out")))


def draw(G):
    color_map = [
        "red"
        if n == "out"
        else (
            "yellow"
            if n == "you"
            else (
                "blue"
                if n == "svr"
                else ("black" if n == "fft" else ("red" if n == "dac" else "green"))
            )
        )
        for n in G.nodes
    ]
    pos = nx.spring_layout(G)
    fig = matplotlib.pyplot.figure(figsize=(15, 15))
    nx.draw(G, ax=fig.add_subplot(), node_color=color_map, pos=pos, node_size=5)
    fig.savefig("graph.png")
    print("done drawing")


class PathCount:
    def __init__(self, tup=None):
        if tup is None:
            self.tup = (0, 0, 0, 0)
        else:
            self.tup = tup

    def __repr__(self):
        return repr(self.tup)

    def __add__(self, other):
        s = map(sum, zip(self.tup, other.tup))
        return PathCount(tup=tuple(s))


def solution2():
    edges = dict()
    for line in lines:
        head, rest = line.split(": ")
        outputs = rest.split(" ")
        edges[head] = outputs

    G = nx.DiGraph()
    for item in edges.items():
        for output in item[1]:
            G.add_edge(item[0], output)

    # draw(G)

    topo = list(nx.topological_sort(G))

    paths = defaultdict(PathCount)
    paths["svr"].tup = (1, 0, 0, 0)

    for node in topo:
        path = paths[node]
        if node == "fft":
            a, b, c, d = path.tup
            path.tup = (0, a + b, 0, c + d)
        elif node == "dac":
            a, b, c, d = path.tup
            path.tup = (0, 0, a + c, b + d)
        elif node == "out":
            return path.tup[3]

        for other in edges[node]:
            paths[other] += path


@wrap
def main():
    yield solution1()
    yield solution2()
    yield 0


if __name__ == "__main__":
    lines = load()
    main()
