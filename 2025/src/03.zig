const std = @import("std");
const helper = @import("./helper.zig");

const Allocator = std.mem.Allocator;
const Timer = std.time.Timer;
const expect = std.testing.expect;
const math = std.math;
const print = std.debug.print;

// ~~~ Lobby ~~~
const day = "03";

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
    const expected: Result = .{ .task1 = 357, .task2 = 3121910778619 };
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

    var result: [2]u64 = @splat(0);
    const target_length: [2]u4 = [_]u4{ 2, 12 };

    // Iterate over lines
    var iterator = std.mem.splitScalar(u8, input[0 .. input.len - 1], '\n');
    while (iterator.next()) |line| {
        for (target_length, 0..) |length, task| {
            // lower and upper bound to search for each digit
            var lower: usize = 0;
            var upper = line.len - length + 1;

            var joltage: u64 = 0;
            while (upper <= line.len) : (upper += 1) {
                // update lower bound to be behind found digit
                lower += std.mem.indexOfMax(u8, line[lower..upper]);
                joltage = joltage * 10 + (line[lower] - '0');
                lower += 1;
            }
            result[task] += joltage;
        }
    }

    return .{ .task1 = result[0], .task2 = result[1] };
}
