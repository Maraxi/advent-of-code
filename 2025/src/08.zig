const std = @import("std");
const helper = @import("./helper.zig");

const Allocator = std.mem.Allocator;
const ArrayList = std.ArrayList;
const PriorityQueue = std.PriorityQueue;
const Timer = std.time.Timer;
const expect = std.testing.expect;
const math = std.math;
const mem = std.mem;
const print = std.debug.print;
const parseDecimal = helper.parseDecimal;

// ~~~ Playground ~~~
const day = "08";

// from previous run. Adjust to different input if needed
const cut_off_distance_hint = 235_000_000;

const Result = struct { task1: u64 = 0, task2: u64 = 0 };

pub fn main() !void {
    var total_timer = Timer.start() catch unreachable;

    const result = try solution("input");

    const total_time = total_timer.read();

    print("day {s} | Part 1: {d:>20} | Part 2: {d:>20} | Total time: {D}\n", .{ day, result.task1, result.task2, total_time });
}

test "sample" {
    const result = try solution("sample");
    const expected: Result = .{ .task1 = 40, .task2 = 25272 };
    print("{any}\n", .{result});
    print("{any}\n", .{expected});
    try expect(std.meta.eql(result, expected));
}

fn solution(comptime file_extension: []const u8) !Result {
    // Setup memory allocator
    var arena: std.heap.ArenaAllocator = .init(std.heap.page_allocator);
    defer arena.deinit();
    const allocator = arena.allocator();

    // Fetch data
    const input = try helper.read_file(allocator, day ++ "." ++ file_extension);

    var result: Result = .{};

    var points: ArrayList(Point) = .empty;
    var edges: PriorityQueue(Edge, void, lessThan) = .init(allocator, {});

    // Iterate over lines
    var iterator = std.mem.splitScalar(u8, input[0 .. input.len - 1], '\n');
    while (iterator.next()) |line| {
        const first_comma = mem.indexOfScalar(u8, line, ',').?;
        const second_comma = mem.indexOfScalarPos(u8, line, first_comma + 1, ',').?;

        const point = Point{
            try parseDecimal(i32, line[0..first_comma]),
            try parseDecimal(i32, line[first_comma + 1 .. second_comma]),
            try parseDecimal(i32, line[second_comma + 1 ..]),
        };

        for (points.items, 0..) |other_point, other_index| {
            const length = l2_squared(point, other_point);
            if (length < cut_off_distance_hint) {
                const edge: Edge = .{ .left = other_index, .right = points.items.len, .len = length };
                try edges.add(edge);
            }
        }
        try points.append(allocator, point);
    }

    var connections: ConnectedComponents(u10) = try .init(allocator, points.items.len);

    const task1connections: usize = if (points.items.len < 25) 10 else 1000;
    for (0..task1connections) |_| _ = connections.connect(edges.remove());

    var task1result: Best3(u32) = .{};
    for (connections.components) |size| task1result.add(size);
    result.task1 = task1result.result();

    while (true) {
        const edge = edges.remove();
        if (connections.connect(edge)) {
            const x_left = points.items[edge.left][0];
            const x_right = points.items[edge.right][0];
            result.task2 = @intCast(x_left * x_right);
            // print("Longest distance: {}\n", .{l2_squared(points.items[edge.left], points.items[edge.right])});
            return result;
        }
    }
}

const Point = @Vector(3, i64);

fn l2_squared(left: Point, right: Point) u64 {
    const diff = left - right;
    const square = diff * diff;
    return @intCast(@reduce(.Add, square));
}

const Edge = struct {
    left: usize,
    right: usize,
    len: u64,
};

fn lessThan(context: void, a: Edge, b: Edge) std.math.Order {
    _ = context;
    return std.math.order(a.len, b.len);
}

pub fn ConnectedComponents(T: type) type {
    return struct {
        components: []T,
        pointers: []ComponentPointer(T),

        pub fn init(allocator: Allocator, length: usize) !@This() {
            var components: ArrayList(T) = .empty;
            try components.ensureTotalCapacity(allocator, length);
            try components.appendNTimesBounded(1, length);

            var pointers: ArrayList(ComponentPointer(T)) = .empty;
            try pointers.ensureTotalCapacity(allocator, length);
            for (0..length) |index| {
                try pointers.appendBounded(.{ .component = @intCast(index) });
            }

            return .{ .components = components.items, .pointers = pointers.items };
        }

        fn find_component(self: @This(), pointer: T) T {
            sw: switch (self.pointers[pointer]) {
                .indirect => |ptr| continue :sw self.pointers[ptr],
                .component => |ptr| return ptr,
            }
        }

        pub fn connect(self: @This(), edge: Edge) bool {
            const left: T = @intCast(edge.left);
            const right: T = @intCast(edge.right);
            const left_pointer = self.find_component(left);
            const right_pointer = self.find_component(right);

            if (left_pointer == right_pointer) return false;

            const large_component, const small_component = if (self.components[left_pointer] >= self.components[right_pointer]) .{ left_pointer, right_pointer } else .{ right_pointer, left_pointer };

            // join components
            self.components[large_component] += self.components[small_component];
            self.components[small_component] = 0;
            self.pointers[small_component] = .{ .indirect = large_component };

            return self.components[large_component] == self.components.len;
        }
    };
}

fn ComponentPointer(T: type) type {
    return union(enum) { component: T, indirect: T };
}

pub fn Best3(comptime T: type) type {
    return struct {
        elements: [3]T = @splat(0),

        pub fn add(self: *@This(), element: T) void {
            if (element > self.elements[2]) {
                self.elements[2] = element;

                for ([_]usize{ 1, 0 }) |index| {
                    if (self.elements[index + 1] > self.elements[index]) {
                        std.mem.swap(T, &self.elements[index], &self.elements[index + 1]);
                    }
                }
            }
        }

        pub fn result(self: @This()) T {
            return self.elements[0] * self.elements[1] * self.elements[2];
        }
    };
}
