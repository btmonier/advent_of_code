fun main() {
    val input = readInput("day_17")
    val registerA = input[0].substringAfter(": ").toLong()
    val registerB = input[1].substringAfter(": ").toLong()
    val registerC = input[2].substringAfter(": ").toLong()
    val program = input[4].substringAfter(": ").split(",").map { it.toInt() }
    println("Part 1 answer: ${runProgram(program, registerA, registerB, registerC).joinToString(",")}")
    println("Part 2 answer: ${lowestQuine(program)}")
}

private fun lowestQuine(program: List<Int>): Long {
    fun search(index: Int, registerA: Long): Long? {
        if (index < 0) return registerA
        for (digit in 0..7) {
            val candidate = (registerA shl 3) or digit.toLong()
            val output = runProgram(program, candidate, 0, 0)
            if (output == program.subList(index, program.size).map { it.toLong() }) {
                search(index - 1, candidate)?.let { return it }
            }
        }
        return null
    }
    return search(program.lastIndex, 0) ?: error("No initial A reproduces the program")
}

private fun runProgram(program: List<Int>, startA: Long, startB: Long, startC: Long): List<Long> {
    var registerA = startA
    var registerB = startB
    var registerC = startC
    var instructionPointer = 0
    val output = mutableListOf<Long>()

    fun combo(operand: Int): Long = when (operand) {
        in 0..3 -> operand.toLong()
        4 -> registerA
        5 -> registerB
        6 -> registerC
        else -> error("Invalid combo operand $operand")
    }

    fun divide(power: Long): Long = if (power >= Long.SIZE_BITS) 0 else registerA ushr power.toInt()

    while (instructionPointer + 1 < program.size) {
        val opcode = program[instructionPointer]
        val operand = program[instructionPointer + 1]
        when (opcode) {
            0 -> registerA = divide(combo(operand))
            1 -> registerB = registerB xor operand.toLong()
            2 -> registerB = combo(operand) and 7
            3 -> if (registerA != 0L) {
                instructionPointer = operand
                continue
            }
            4 -> registerB = registerB xor registerC
            5 -> output.add(combo(operand) and 7)
            6 -> registerB = divide(combo(operand))
            7 -> registerC = divide(combo(operand))
        }
        instructionPointer += 2
    }
    return output
}
