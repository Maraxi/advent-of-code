const std = @import("std");
const helper = @import("./helper.zig");

const Allocator = std.mem.Allocator;
const Timer = std.time.Timer;
const expect = std.testing.expect;
const print = std.debug.print;

// ~~~ Secret Entrance ~~~
const day = "01";

const Result = struct { task1: u16 = 0, task2: u16 = 0 };

pub fn main() !void {
    var total_timer = Timer.start() catch unreachable;

    const result = try solution("input");

    const total_time = total_timer.read();

    print("day {s} | Part 1: {d:>20} | Part 2: {d:>20} | Total time: {D}\n", .{ day, result.task1, result.task2, total_time });
}

test "sample" {
    const result = try solution("sample");
    const expected: Result = .{ .task1 = 3, .task2 = 6 };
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
    var position: i16 = 50;

    // Iterate over lines
    var iterator = std.mem.splitScalar(u8, input[0 .. input.len - 1], '\n');
    while (iterator.next()) |line| {
        const sign: i2 = if (line[0] == 'L') -1 else 1;
        const number: u15 = try std.fmt.parseInt(u15, line[1..], 10);
        const turn: i16 = sign * @as(i16, number);

        // count full loops
        result.task2 += number / 100;

        // check going past 0; starting from 0 and going left does not count
        const intermediate: i16 = position + @rem(turn, 100);
        if (intermediate > 100 or (position != 0 and intermediate < 0)) {
            result.task2 += 1;
        }

        position = @mod(intermediate, 100);
        if (position == 0) {
            result.task1 += 1;
            result.task2 += 1;
        }
    }

    return result;
}
