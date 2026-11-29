fun main() {
    val stones = readInput("day_11").single().split(" ").map { it.toLong() }

    fun blink(counts: Map<Long, Long>): Map<Long, Long> {
        val next = mutableMapOf<Long, Long>()
        fun add(stone: Long, count: Long) {
            next[stone] = (next[stone] ?: 0L) + count
        }
        for ((stone, count) in counts) {
            if (stone == 0L) {
                add(1L, count)
                continue
            }
            val digits = stone.toString()
            if (digits.length % 2 == 0) {
                val mid = digits.length / 2
                add(digits.substring(0, mid).toLong(), count)
                add(digits.substring(mid).toLong(), count)
            } else {
                add(stone * 2024, count)
            }
        }
        return next
    }

    fun countAfter(blinks: Int): Long {
        var counts = stones.groupingBy { it }.eachCount().mapValues { it.value.toLong() }
        repeat(blinks) { counts = blink(counts) }
        return counts.values.sum()
    }

    println("Part 1 answer: ${countAfter(25)}")
    println("Part 2 answer: ${countAfter(75)}")
}
