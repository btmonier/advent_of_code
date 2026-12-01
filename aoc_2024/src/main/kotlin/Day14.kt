fun main() {
    val number = Regex("-?\\d+")
    val robots = readInput("day_14").map { line ->
        val (x, y, vX, vY) = number.findAll(line).map { it.value.toInt() }.toList()
        Robot(x, y, vX, vY)
    }

    val width = 101
    val height = 103
    println("Part 1 answer: ${safetyFactor(robots, width, height, seconds = 100)}")
    println("Part 2 answer: ${easterEggSecond(robots, width, height)}")
}

private data class Robot(val x: Int, val y: Int, val vX: Int, val vY: Int)

private fun safetyFactor(robots: List<Robot>, width: Int, height: Int, seconds: Int): Int {
    val midX = width / 2
    val midY = height / 2
    val counts = IntArray(4)
    for (robot in robots) {
        val x = wrap(robot.x + robot.vX * seconds, width)
        val y = wrap(robot.y + robot.vY * seconds, height)
        val quadrant = when {
            x < midX && y < midY -> 0
            x > midX && y < midY -> 1
            x < midX && y > midY -> 2
            x > midX && y > midY -> 3
            else -> continue
        }
        counts[quadrant]++
    }
    return counts.fold(1) { product, count -> product * count }
}

private fun easterEggSecond(robots: List<Robot>, width: Int, height: Int): Int {
    var bestSecond = 0
    var bestNeighbors = -1
    for (second in 0 until width * height) {
        val occupied = robots.map { robot ->
            wrap(robot.x + robot.vX * second, width) to wrap(robot.y + robot.vY * second, height)
        }.toSet()
        val neighbors = occupied.count { (x, y) ->
            (x + 1 to y) in occupied || (x - 1 to y) in occupied ||
                (x to y + 1) in occupied || (x to y - 1) in occupied
        }
        if (neighbors > bestNeighbors) {
            bestNeighbors = neighbors
            bestSecond = second
        }
    }
    return bestSecond
}

private fun wrap(value: Int, size: Int): Int {
    val remainder = value % size
    return if (remainder < 0) remainder + size else remainder
}
