fun main() {
    val grid = readInput("day_08")
    val rows = grid.size
    val cols = grid[0].length

    val antennas = buildMap<Char, MutableList<Pair<Int, Int>>> {
        for (r in grid.indices) {
            for (c in grid[r].indices) {
                val frequency = grid[r][c]
                if (frequency != '.') getOrPut(frequency) { mutableListOf() }.add(r to c)
            }
        }
    }

    fun inBounds(r: Int, c: Int) = r in 0 until rows && c in 0 until cols

    fun gcd(a: Int, b: Int): Int {
        var x = kotlin.math.abs(a)
        var y = kotlin.math.abs(b)
        while (y != 0) {
            val remainder = x % y
            x = y
            y = remainder
        }
        return x
    }

    val part1 = mutableSetOf<Pair<Int, Int>>()
    val part2 = mutableSetOf<Pair<Int, Int>>()
    for (positions in antennas.values) {
        for (i in positions.indices) {
            for (j in i + 1 until positions.size) {
                val (r1, c1) = positions[i]
                val (r2, c2) = positions[j]
                val near = listOf(
                    (2 * r1 - r2) to (2 * c1 - c2),
                    (2 * r2 - r1) to (2 * c2 - c1),
                )
                for ((r, c) in near) {
                    if (inBounds(r, c)) part1.add(r to c)
                }

                val step = gcd(r2 - r1, c2 - c1)
                val dr = (r2 - r1) / step
                val dc = (c2 - c1) / step
                for (direction in listOf(1, -1)) {
                    var r = r1
                    var c = c1
                    while (inBounds(r, c)) {
                        part2.add(r to c)
                        r += dr * direction
                        c += dc * direction
                    }
                }
            }
        }
    }

    println("Part 1 answer: ${part1.size}")
    println("Part 2 answer: ${part2.size}")
}
