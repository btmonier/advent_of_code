fun main() {
    val input = readInput("day_15")
    val split = input.indexOf("")
    val warehouse = input.take(split)
    val moves = input.drop(split + 1).joinToString("")
    val directions = mapOf(
        '^' to (-1 to 0),
        'v' to (1 to 0),
        '<' to (0 to -1),
        '>' to (0 to 1),
    )

    println("Part 1 answer: ${gps(moveNarrow(warehouse, moves, directions), 'O')}")
    println("Part 2 answer: ${gps(moveWide(widen(warehouse), moves, directions), '[')}")
}

private fun moveNarrow(
    warehouse: List<String>,
    moves: String,
    directions: Map<Char, Pair<Int, Int>>,
): Array<CharArray> {
    val grid = warehouse.map { it.toCharArray() }.toTypedArray()
    var robotRow = 0
    var robotCol = 0
    for (row in grid.indices) {
        val col = grid[row].indexOf('@')
        if (col != -1) {
            robotRow = row
            robotCol = col
            break
        }
    }

    for (move in moves) {
        val (dRow, dCol) = directions.getValue(move)
        val nextRow = robotRow + dRow
        val nextCol = robotCol + dCol
        when (grid[nextRow][nextCol]) {
            '#' -> continue
            '.' -> {
                grid[robotRow][robotCol] = '.'
                grid[nextRow][nextCol] = '@'
                robotRow = nextRow
                robotCol = nextCol
            }
            'O' -> {
                var boxRow = nextRow
                var boxCol = nextCol
                while (grid[boxRow][boxCol] == 'O') {
                    boxRow += dRow
                    boxCol += dCol
                }
                if (grid[boxRow][boxCol] != '.') continue
                grid[boxRow][boxCol] = 'O'
                grid[nextRow][nextCol] = '@'
                grid[robotRow][robotCol] = '.'
                robotRow = nextRow
                robotCol = nextCol
            }
        }
    }
    return grid
}

private fun widen(warehouse: List<String>): Array<CharArray> =
    warehouse.map { row ->
        buildString(row.length * 2) {
            for (tile in row) {
                append(
                    when (tile) {
                        '#' -> "##"
                        'O' -> "[]"
                        '@' -> "@."
                        else -> ".."
                    },
                )
            }
        }.toCharArray()
    }.toTypedArray()

private fun moveWide(
    grid: Array<CharArray>,
    moves: String,
    directions: Map<Char, Pair<Int, Int>>,
): Array<CharArray> {
    var robotRow = 0
    var robotCol = 0
    for (row in grid.indices) {
        val col = grid[row].indexOf('@')
        if (col != -1) {
            robotRow = row
            robotCol = col
            break
        }
    }

    for (move in moves) {
        val (dRow, dCol) = directions.getValue(move)
        val moving = mutableListOf<Triple<Int, Int, Char>>()
        val seen = mutableSetOf<Pair<Int, Int>>()
        val stack = ArrayDeque<Pair<Int, Int>>()
        stack.add(robotRow to robotCol)
        var blocked = false
        while (stack.isNotEmpty()) {
            val (row, col) = stack.removeLast()
            if (!seen.add(row to col)) continue
            moving.add(Triple(row, col, grid[row][col]))
            val nextRow = row + dRow
            val nextCol = col + dCol
            when (grid[nextRow][nextCol]) {
                '#' -> {
                    blocked = true
                    break
                }
                '[' -> {
                    stack.add(nextRow to nextCol)
                    stack.add(nextRow to nextCol + 1)
                }
                ']' -> {
                    stack.add(nextRow to nextCol)
                    stack.add(nextRow to nextCol - 1)
                }
            }
        }
        if (blocked) continue
        for ((row, col, _) in moving) grid[row][col] = '.'
        for ((row, col, tile) in moving) grid[row + dRow][col + dCol] = tile
        robotRow += dRow
        robotCol += dCol
    }
    return grid
}

private fun gps(grid: Array<CharArray>, box: Char): Int =
    grid.indices.sumOf { row ->
        grid[row].indices.sumOf { col ->
            if (grid[row][col] == box) 100 * row + col else 0
        }
    }
