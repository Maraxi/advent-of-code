const std = @import("std");
const helper = @import("./helper.zig");

const Allocator = std.mem.Allocator;
const ArrayList = std.ArrayList;
const Timer = std.time.Timer;
const expect = std.testing.expect;
const math = std.math;
const mem = std.mem;
const print = std.debug.print;

// ~~~ Laboratories ~~~
const day = "07";

const Result = struct { task1: u64 = 0, task2: u64 = 0 };

pub fn main() !void {
    var total_timer = Timer.start() catch unreachable;

    const result = try solution("input");

    const total_time = total_timer.read();

    print(
        \\Part 1: {d}
        \\Part 2: {d}
        \\Total time: {D}
        \\
    , .{ result.task1, result.task2, total_time });
}

test "sample" {
    const result = try solution("sample");
    const expected: Result = .{ .task1 = 21, .task2 = 40 };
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
    const line_len = mem.indexOfScalar(u8, input, '\n').? + 1;
    const lines = input.len / line_len;

    var tachyons = ArrayList(u64).empty;
    try tachyons.appendNTimes(allocator, 0, line_len - 1);

    const middle = mem.indexOfScalar(u8, input, 'S').?;
    tachyons.items[middle] = 1;

    var result: Result = .{};

    for (1..lines / 2) |level| {
        // every second level in the tree is empty, also no splitter on the left or right edge
        const offset = line_len * level * 2;
        const left_range = @max(1, middle - level + 1);
        const right_range = @min(line_len - 2, middle + level);

        for (input[offset + left_range .. offset + right_range], left_range..) |char, index| {
            switch (char) {
                '.' => continue,
                '^' => {
                    if (tachyons.items[index] > 0) {
                        result.task1 += 1;
                        tachyons.items[index - 1] += tachyons.items[index];
                        tachyons.items[index + 1] += tachyons.items[index];
                        tachyons.items[index] = 0;
                    }
                },
                else => unreachable,
            }
        }
    }
    for (tachyons.items) |number| result.task2 += number;

    return result;
}
