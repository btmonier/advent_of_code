fun main() {
    val grid = readInput("day_12")
    val rows = grid.size
    val cols = grid[0].length
    val directions = listOf(-1 to 0, 1 to 0, 0 to -1, 0 to 1)
    val corners = listOf(
        -1 to 0 to (0 to -1),
        -1 to 0 to (0 to 1),
        1 to 0 to (0 to -1),
        1 to 0 to (0 to 1),
    )
    val seen = Array(rows) { BooleanArray(cols) }

    fun inRegion(row: Int, col: Int, plant: Char) =
        row in 0 until rows && col in 0 until cols && grid[row][col] == plant

    var perimeterPrice = 0L
    var sidePrice = 0L
    for (startRow in 0 until rows) {
        for (startCol in 0 until cols) {
            if (seen[startRow][startCol]) continue
            val plant = grid[startRow][startCol]
            val stack = ArrayDeque<Pair<Int, Int>>()
            val cells = mutableListOf<Pair<Int, Int>>()
            stack.add(startRow to startCol)
            seen[startRow][startCol] = true
            var perimeter = 0
            while (stack.isNotEmpty()) {
                val (row, col) = stack.removeLast()
                cells.add(row to col)
                for ((dRow, dCol) in directions) {
                    val nextRow = row + dRow
                    val nextCol = col + dCol
                    if (!inRegion(nextRow, nextCol, plant)) {
                        perimeter++
                    } else if (!seen[nextRow][nextCol]) {
                        seen[nextRow][nextCol] = true
                        stack.add(nextRow to nextCol)
                    }
                }
            }
            var sides = 0
            for ((row, col) in cells) {
                for ((first, second) in corners) {
                    val (dRow, dCol) = first
                    val (dRow2, dCol2) = second
                    val edgeA = inRegion(row + dRow, col + dCol, plant)
                    val edgeB = inRegion(row + dRow2, col + dCol2, plant)
                    val diagonal = inRegion(row + dRow + dRow2, col + dCol + dCol2, plant)
                    if (!edgeA && !edgeB) sides++
                    if (edgeA && edgeB && !diagonal) sides++
                }
            }
            val area = cells.size.toLong()
            perimeterPrice += area * perimeter
            sidePrice += area * sides
        }
    }

    println("Part 1 answer: $perimeterPrice")
    println("Part 2 answer: $sidePrice")
}
