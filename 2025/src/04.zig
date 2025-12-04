const std = @import("std");
const helper = @import("./helper.zig");

const Allocator = std.mem.Allocator;
const Timer = std.time.Timer;
const expect = std.testing.expect;
const math = std.math;
const print = std.debug.print;
const containsAtLeast = std.mem.containsAtLeastScalar;

// ~~~ Printing Department ~~~
const day = "04";

const Result = struct { task1: u16 = 0, task2: u16 = 0 };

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
    const expected: Result = .{ .task1 = 13, .task2 = 43 };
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

    // Prepare space for result
    var result: Result = .{};

    // Parse Grid
    var grid: Grid = try Grid.create(allocator, input);

    var queue: std.MultiArrayList(PaperRoll) = .empty;
    try queue.ensureTotalCapacity(allocator, grid.content.len / 5);

    // count "loose" paper rolls
    for (grid.content) |maybe_paper_roll| {
        if (maybe_paper_roll) |paper_roll| {
            if (paper_roll.neighbors.count() < 4) {
                result.task1 += 1;
                queue.appendAssumeCapacity(paper_roll);
            }
        }
    }

    // remove paper rolls
    while (queue.pop()) |paper_roll| {
        if (grid.content[paper_roll.location] == null) continue;

        grid.content[paper_roll.location] = null;
        result.task2 += 1;

        // update neighbors
        var bit_iterator = paper_roll.neighbors.iterator(.{});
        while (bit_iterator.next()) |direction| {
            const other_index = grid.offset(paper_roll.location, @intCast(direction)).?;
            if (grid.content[other_index]) |*other_roll| {
                other_roll.neighbors.toggle(7 - direction);
                if (other_roll.neighbors.count() < 4) queue.appendAssumeCapacity(other_roll.*);
            }
        }
    }

    return result;
}

const PaperRoll = struct {
    // For element x the neighbors in the grid are indicated by the following bits in the bit_set
    //  0  1  2
    //  3  x  4
    //  5  6  7
    // The opposite of any direction "d" is always "7 - d"
    neighbors: std.bit_set.IntegerBitSet(8) = .initEmpty(),
    // index inside the Array in Grid
    location: usize,
};

const Grid = struct {
    // Grid stored as single array by concatenating the lines
    content: []?PaperRoll,
    rows: usize,
    columns: usize,

    // Create a populated array from the content in input
    fn create(allocator: Allocator, input: []const u8) !Grid {
        // Iterate over lines
        var iterator = std.mem.splitScalar(u8, input[0 .. input.len - 1], '\n');

        const columns = iterator.peek().?.len;
        const rows = input.len / (columns + 1); // ignore new lines when calculating row count

        const content: []?PaperRoll = try allocator.alloc(?PaperRoll, rows * columns);
        var grid: Grid = .{ .content = content, .rows = rows, .columns = columns };

        var index: usize = 0;
        while (iterator.next()) |line| {
            for (line) |char| {
                defer index += 1;

                switch (char) {
                    // initialize for each char
                    '.' => grid.content[index] = null,
                    '@' => {
                        var paper_roll: PaperRoll = .{ .location = index };
                        defer grid.content[index] = paper_roll;

                        // only connect to already existing rolls either top or left
                        for (0..4) |neighbor| {
                            const maybe_other = grid.offset(index, @intCast(neighbor));
                            if (maybe_other) |other_index| {
                                if (grid.content[other_index]) |*other| {
                                    // add connection in both directions
                                    paper_roll.neighbors.toggle(neighbor);
                                    other.neighbors.toggle(7 - neighbor);
                                }
                            }
                        }
                    },
                    else => unreachable,
                }
            }
        }

        return grid;
    }

    // find the index of the neighbor compared to the given current index
    fn offset(self: *const Grid, current: usize, neighbor: usize) ?usize {
        // do not cross left bound
        if (current % self.columns == 0 and containsAtLeast(usize, &[_]usize{ 0, 3, 5 }, 1, neighbor)) {
            return null;
        }
        // do not cross right bound
        if (current % self.columns == self.columns - 1 and containsAtLeast(usize, &[_]usize{ 2, 4, 7 }, 1, neighbor)) {
            return null;
        }

        const value = switch (neighbor) {
            0 => std.math.sub(usize, current, self.columns + 1),
            1 => std.math.sub(usize, current, self.columns),
            2 => std.math.sub(usize, current, self.columns - 1),
            3 => std.math.sub(usize, current, 1),
            4 => current + 1,
            5 => current + self.columns - 1,
            6 => current + self.columns,
            7 => current + self.columns + 1,
            else => unreachable,
        } catch null;

        return value;
    }
};
