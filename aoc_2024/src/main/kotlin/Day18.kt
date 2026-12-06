import java.util.ArrayDeque

fun main() {
    val bytes = readInput("day_18").map { line ->
        val (x, y) = line.split(",").map { it.toInt() }
        x to y
    }
    println("Part 1 answer: ${shortestPath(bytes, size = 71, fallen = 1024)}")
    println("Part 2 answer: ${firstBlockingByte(bytes, size = 71)}")
}

private fun firstBlockingByte(bytes: List<Pair<Int, Int>>, size: Int): String {
    var low = 0
    var high = bytes.size
    while (low < high) {
        val mid = (low + high) / 2
        if (shortestPath(bytes, size, mid) == null) high = mid else low = mid + 1
    }
    val (x, y) = bytes[low - 1]
    return "$x,$y"
}

private fun shortestPath(bytes: List<Pair<Int, Int>>, size: Int, fallen: Int): Int? {
    val corrupted = bytes.take(fallen).toSet()
    val goal = size - 1 to size - 1
    val directions = listOf(0 to 1, 0 to -1, 1 to 0, -1 to 0)
    val queue = ArrayDeque<Pair<Int, Int>>()
    val seen = HashSet<Pair<Int, Int>>()
    queue.add(0 to 0)
    seen.add(0 to 0)
    var steps = 0
    while (queue.isNotEmpty()) {
        repeat(queue.size) {
            val (x, y) = queue.removeFirst()
            if (x to y == goal) return steps
            for ((dx, dy) in directions) {
                val nextX = x + dx
                val nextY = y + dy
                val next = nextX to nextY
                if (nextX !in 0 until size || nextY !in 0 until size || next in corrupted || !seen.add(next)) continue
                queue.add(next)
            }
        }
        steps++
    }
    return null
}
