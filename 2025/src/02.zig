const std = @import("std");
const helper = @import("./helper.zig");

const Allocator = std.mem.Allocator;
const Timer = std.time.Timer;
const expect = std.testing.expect;
const math = std.math;
const print = std.debug.print;

// ~~~ Gift Shop ~~~
const day = "02";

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
    const expected: Result = .{ .task1 = 1227775554, .task2 = 4174379265 };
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

    // Iterate over chunks
    var iterator = std.mem.splitScalar(u8, input[0 .. input.len - 1], ',');
    while (iterator.next()) |line| {
        var value_iterator = std.mem.splitScalar(u8, line, '-');

        const lower_str = value_iterator.first();
        const upper_str = value_iterator.next().?;

        const lower = try std.fmt.parseInt(u64, lower_str, 10);
        const upper = try std.fmt.parseInt(u64, upper_str, 10);

        var matches: u64 = try check_splitting(lower, upper, 2);
        result.task1 += matches;
        result.task2 += matches;

        inline for ([_]u8{ 3, 5, 7 }) |repetition| {
            matches = try check_splitting(lower, upper, repetition);
            result.task2 += matches;
        }
    }

    return result;
}

fn check_splitting(lower: u64, upper: u64, comptime repetition: u8) !u64 {
    var total: u64 = 0;
    const lower_len = math.log10_int(lower) + 1;
    const upper_len = math.log10_int(upper) + 1;

    for (lower_len..upper_len + 1) |length| {
        // no partition into equal parts possible
        if (length % repetition != 0) continue;

        // length of unit to be repeated
        const unit: u8 = @intCast(length / repetition);

        const divisor = try math.powi(u64, 10, unit * (repetition - 1));
        // leading digits of lower; or 10..0
        const smallest: u64 = if (lower_len == length) lower / divisor else try math.powi(u64, 10, unit - 1);
        // leading digits of upper; or 99..9
        const biggest = if (upper_len == length) upper / divisor else try math.powi(u64, 10, unit) - 1;

        // something like 100010001 for repetition = 3 and unit = 4
        var multiplier: u64 = 1;
        for (1..repetition) |power| {
            multiplier += try math.powi(u64, 10, unit * @as(u64, power));
        }

        var valids: u64 = 0;
        const lower_bound = if (multiplier * smallest >= lower) smallest else smallest + 1;
        const upper_bound = if (multiplier * biggest <= upper) biggest else biggest - 1;
        if (lower_bound <= upper_bound) {
            for (lower_bound..upper_bound + 1) |number| {
                // edge case for multiple of single digit with length 6|10.
                // only count the number if repetition=2 and ignore it when repetition=3|5.
                // the relevant case to ignore is 'xx' for any single digit 'x'.
                if (repetition == 2 or unit != 2 or number % 11 != 0) {
                    valids += number;
                }
            }
        }
        total += multiplier * valids;
    }
    return total;
}
