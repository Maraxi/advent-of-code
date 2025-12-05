const std = @import("std");
const helper = @import("./helper.zig");

const Allocator = std.mem.Allocator;
const MultiArrayList = std.MultiArrayList;
const Timer = std.time.Timer;
const expect = std.testing.expect;
const math = std.math;
const parseInt = std.fmt.parseInt;
const print = std.debug.print;

// ~~~ Cafeteria ~~~
const day = "05";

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
    const expected: Result = .{ .task1 = 3, .task2 = 14 };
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

    var ranges: MultiArrayList(Range) = .empty;
    try ranges.ensureTotalCapacity(allocator, 200);

    // Iterate over lines
    var iterator = std.mem.splitScalar(u8, input[0 .. input.len - 1], '\n');
    while (iterator.next()) |line| {
        // break between sections
        if (line.len == 0) break;
        try addToArray(&ranges, line);
    }

    const slice: MultiArrayList(Range).Slice = ranges.slice();
    sortArray(ranges, slice);
    const lower_bounds = slice.items(.lower);
    const upper_bounds = slice.items(.upper);

    // remaining lines with single items
    while (iterator.next()) |item| {
        const number = try parseInt(u64, item, 10);
        for (lower_bounds, upper_bounds) |low, high| {
            if (low > number) break;
            if (low <= number and number <= high) {
                result.task1 += 1;
                break;
            }
        }
    }

    var counted_until: u64 = 0;
    for (lower_bounds, upper_bounds) |low, high| {
        const range_start: u64 = @max(low, counted_until);
        const range_end: u64 = high + 1;

        if (range_start < range_end) {
            result.task2 += range_end - range_start;
            counted_until = range_end;
        }
    }

    return result;
}

fn sortArray(array: MultiArrayList(Range), slice: MultiArrayList(Range).Slice) void {
    array.sortUnstable(struct {
        lowers: []const u64,
        uppers: []const u64,
        pub fn lessThan(ctx: @This(), lhs: usize, rhs: usize) bool {
            if (ctx.lowers[lhs] < ctx.lowers[rhs]) return true;
            if (ctx.lowers[lhs] > ctx.lowers[rhs]) return false;
            return ctx.uppers[lhs] < ctx.uppers[rhs];
        }
    }{ .lowers = slice.items(.lower), .uppers = slice.items(.upper) });
}

fn addToArray(array: *MultiArrayList(Range), line: []const u8) !void {
    const middle = std.mem.indexOfScalar(u8, line, '-').?;
    const lower = try parseInt(u64, line[0..middle], 10);
    const upper = try parseInt(u64, line[middle + 1 ..], 10);
    const range: Range = .{ .lower = lower, .upper = upper };
    array.appendAssumeCapacity(range);
}

const Range = struct {
    lower: u64,
    upper: u64,

    pub fn lessThan(self: Range, lhs: usize, rhs: usize) bool {
        _ = self;
        if (lhs.lower < rhs.lower) return true;
        if (lhs.lower > rhs.lower) return false;
        return lhs.upper < rhs.upper;
    }
};
