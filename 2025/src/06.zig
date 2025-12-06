const std = @import("std");
const helper = @import("./helper.zig");

const Allocator = std.mem.Allocator;
const Timer = std.time.Timer;
const expect = std.testing.expect;
const math = std.math;
const mem = std.mem;
const parseInt = std.fmt.parseInt;
const print = std.debug.print;

// ~~~ Trash Compactor ~~~
const day = "06";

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
    const expected: Result = .{ .task1 = 4277556, .task2 = 3263827 };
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

    var block: Worksheet = .init(input);
    return block.calculate();
}

const Worksheet = struct {
    content: []const u8,
    line_len: usize,
    number_lines: usize,
    result: Result = .{},

    fn init(content: []const u8) Worksheet {
        const line_len = mem.indexOfScalar(u8, content, '\n').? + 1;
        const line_count = content.len / line_len;
        return .{ .content = content, .line_len = line_len, .number_lines = line_count - 1 };
    }

    fn calculate(self: *Worksheet) !Result {
        const operator_line: []const u8 = self.content[self.content.len - self.line_len ..];

        var block_start: usize = 0;
        var operator: u8 = operator_line[0];

        for (operator_line[1..], 1..) |char, index| {
            switch (char) {
                ' ' => continue,
                '+', '*' => {
                    try self.calculateBlock(operator, block_start, index - 1);

                    // prepare next block
                    block_start = index;
                    operator = char;
                },
                '\n' => {
                    try self.calculateBlock(operator, block_start, index);
                },
                else => unreachable,
            }
        }
        return self.result;
    }

    fn calculateBlock(self: *Worksheet, operator: u8, range_begin: usize, range_end: usize) !void {
        var result1: u64 = undefined;
        var result2: u64 = undefined;
        result1, result2 = if (operator == '+') .{ 0, 0 } else .{ 1, 1 };

        for (0..self.number_lines) |line| {
            const offset = line * self.line_len;
            var num: u64 = 0;
            for (self.content[offset + range_begin .. offset + range_end]) |char| {
                if (char == ' ') continue;
                num = num * 10 + (char - '0');
            }

            if (operator == '+') result1 += num else result1 *= num;
        }
        self.result.task1 += result1;

        for (range_begin..range_end) |column| {
            var num: u64 = 0;
            for (0..self.number_lines) |line| {
                const offset = line * self.line_len;
                const char = self.content[offset + column];
                if (char == ' ') continue;
                num = num * 10 + (char - '0');
            }

            if (operator == '+') result2 += num else result2 *= num;
        }
        self.result.task2 += result2;
    }
};
