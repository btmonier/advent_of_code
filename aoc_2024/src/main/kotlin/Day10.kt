fun main() {
    val grid = readInput("day_10").map { line -> line.map { it - '0' } }
    val rows = grid.size
    val cols = grid[0].size
    val directions = listOf(-1 to 0, 1 to 0, 0 to -1, 0 to 1)

    fun score(startRow: Int, startCol: Int): Int {
        val peaks = mutableSetOf<Pair<Int, Int>>()
        val stack = ArrayDeque<Pair<Int, Int>>()
        stack.add(startRow to startCol)
        while (stack.isNotEmpty()) {
            val (row, col) = stack.removeLast()
            val height = grid[row][col]
            if (height == 9) {
                peaks.add(row to col)
                continue
            }
            for ((dRow, dCol) in directions) {
                val nextRow = row + dRow
                val nextCol = col + dCol
                if (nextRow in 0 until rows && nextCol in 0 until cols && grid[nextRow][nextCol] == height + 1) {
                    stack.add(nextRow to nextCol)
                }
            }
        }
        return peaks.size
    }

    val trailCounts = Array(rows) { IntArray(cols) { -1 } }
    fun rating(row: Int, col: Int): Int {
        val cached = trailCounts[row][col]
        if (cached != -1) return cached
        val height = grid[row][col]
        if (height == 9) {
            trailCounts[row][col] = 1
            return 1
        }
        var trails = 0
        for ((dRow, dCol) in directions) {
            val nextRow = row + dRow
            val nextCol = col + dCol
            if (nextRow in 0 until rows && nextCol in 0 until cols && grid[nextRow][nextCol] == height + 1) {
                trails += rating(nextRow, nextCol)
            }
        }
        trailCounts[row][col] = trails
        return trails
    }

    val res01 = grid.indices.sumOf { row ->
        grid[row].indices.sumOf { col ->
            if (grid[row][col] == 0) score(row, col) else 0
        }
    }

    val res02 = grid.indices.sumOf { row ->
        grid[row].indices.sumOf { col ->
            if (grid[row][col] == 0) rating(row, col) else 0
        }
    }

    println("Part 1 answer: $res01")
    println("Part 2 answer: $res02")
}
