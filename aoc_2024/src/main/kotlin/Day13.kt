fun main() {
    val lines = readInput("day_13").filter { it.isNotBlank() }
    val number = Regex("-?\\d+")
    val machines = lines.chunked(3).map { (buttonA, buttonB, prize) ->
        fun values(line: String) = number.findAll(line).map { it.value.toLong() }.toList()
        val (aX, aY) = values(buttonA)
        val (bX, bY) = values(buttonB)
        val (prizeX, prizeY) = values(prize)
        Machine(aX, aY, bX, bY, prizeX, prizeY)
    }

    val tokens = machines.sumOf { it.cheapest(maxPresses = 100) ?: 0L }
    val corrected = 10_000_000_000_000L
    val correctedTokens = machines.sumOf { machine ->
        machine.copy(
            prizeX = machine.prizeX + corrected,
            prizeY = machine.prizeY + corrected,
        ).cheapest() ?: 0L
    }
    println("Part 1 answer: $tokens")
    println("Part 2 answer: $correctedTokens")
}

private data class Machine(
    val aX: Long,
    val aY: Long,
    val bX: Long,
    val bY: Long,
    val prizeX: Long,
    val prizeY: Long,
) {
    fun cheapest(maxPresses: Long? = null): Long? {
        val determinant = aX * bY - aY * bX
        if (determinant == 0L) return if (maxPresses == null) null else cheapestParallel(maxPresses)
        val aPressesNumerator = prizeX * bY - prizeY * bX
        val bPressesNumerator = aX * prizeY - aY * prizeX
        if (aPressesNumerator % determinant != 0L || bPressesNumerator % determinant != 0L) return null
        val aPresses = aPressesNumerator / determinant
        val bPresses = bPressesNumerator / determinant
        if (aPresses < 0 || bPresses < 0) return null
        if (maxPresses != null && (aPresses > maxPresses || bPresses > maxPresses)) return null
        return 3 * aPresses + bPresses
    }

    private fun cheapestParallel(maxPresses: Long): Long? {
        var best: Long? = null
        for (aPresses in 0..maxPresses) {
            val remainingX = prizeX - aPresses * aX
            val remainingY = prizeY - aPresses * aY
            if (bX == 0L && bY == 0L) continue
            val bPresses = when {
                bX != 0L && remainingX % bX == 0L -> remainingX / bX
                bY != 0L && remainingY % bY == 0L -> remainingY / bY
                else -> continue
            }
            if (bPresses !in 0..maxPresses) continue
            if (aPresses * aX + bPresses * bX != prizeX || aPresses * aY + bPresses * bY != prizeY) continue
            val cost = 3 * aPresses + bPresses
            if (best == null || cost < best) best = cost
        }
        return best
    }
}
