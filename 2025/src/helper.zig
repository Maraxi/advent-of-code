const std = @import("std");
const print = std.debug.print;
const Allocator = std.mem.Allocator;

fn check_cwd() !void {
    // assert that we execute the script from the correct working directory

    var buff: [256]u8 = undefined;
    const path = try std.fs.cwd().realpath(".", &buff);

    var iterator = std.mem.splitBackwardsScalar(u8, path, '/');
    const folder = iterator.first();

    if (!std.mem.eql(u8, folder, "2025")) {
        print("Unsuported working directory. Please use '2025'\n", .{});
        return error.UnsuportedWorkingDirectory;
    }
    return;
}

pub fn read_file(allocator: Allocator, comptime file_name: []const u8) ![]const u8 {
    // open the input file for current day and return the content

    try check_cwd();

    const file_path = "input/" ++ file_name;

    const root = std.fs.cwd();
    const maybe_file = root.openFile(file_path, .{});

    if (maybe_file) |file| {
        const stat = file.stat() catch undefined;

        var buffer: [std.heap.pageSize()]u8 = undefined;
        var reader = file.reader(&buffer);
        const content = reader.interface.readAlloc(allocator, stat.size) catch unreachable;

        return content;
    } else |err| {
        print("Can not open {s}", .{file_path});
        return err;
    }
}

pub fn parseDecimal(comptime T: type, buffer: []const u8) !T {
    var decimal: T = 0;
    for (buffer) |digit| {
        switch (digit) {
            '0'...'9' => {},
            else => return error.InvalidCharacter,
        }
        decimal = 10 * decimal + (digit - '0');
    }
    return decimal;
}
