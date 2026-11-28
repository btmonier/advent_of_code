fun main() {
    val map = readInput("day_09").single()

    class FileBlock(val id: Int, var start: Int, val length: Int)
    class Gap(var start: Int, var length: Int)

    val files = mutableListOf<FileBlock>()
    val gaps = mutableListOf<Gap>()
    var position = 0
    var isFile = true
    var nextId = 0
    for (digit in map) {
        val length = digit - '0'
        if (length > 0) {
            if (isFile) files.add(FileBlock(nextId, position, length))
            else gaps.add(Gap(position, length))
        }
        if (isFile) nextId++
        position += length
        isFile = !isFile
    }

    fun checksum(layout: List<FileBlock>): Long = layout.sumOf { file ->
        val span = file.length.toLong()
        val start = file.start.toLong()
        file.id.toLong() * (span * start + span * (span - 1) / 2)
    }

    val blockDisk = buildList {
        var fileId = 0
        var writingFile = true
        for (digit in map) {
            val length = digit - '0'
            repeat(length) { add(if (writingFile) fileId else -1) }
            if (writingFile) fileId++
            writingFile = !writingFile
        }
    }.toMutableList()

    var left = 0
    var right = blockDisk.lastIndex
    while (left < right) {
        while (left < right && blockDisk[left] != -1) left++
        while (left < right && blockDisk[right] == -1) right--
        if (left < right) {
            blockDisk[left] = blockDisk[right]
            blockDisk[right] = -1
            left++
            right--
        }
    }

    val res01 = blockDisk.foldIndexed(0L) { index, sum, fileId ->
        if (fileId == -1) sum else sum + index.toLong() * fileId
    }

    val moved = files.map { FileBlock(it.id, it.start, it.length) }.toMutableList()
    val free = gaps.map { Gap(it.start, it.length) }.toMutableList()
    for (file in moved.asReversed()) {
        val gapIndex = free.indexOfFirst { it.length >= file.length && it.start < file.start }
        if (gapIndex < 0) continue

        val gap = free[gapIndex]
        val oldStart = file.start
        file.start = gap.start
        gap.start += file.length
        gap.length -= file.length
        if (gap.length == 0) free.removeAt(gapIndex)

        val freed = Gap(oldStart, file.length)
        var insertAt = free.indexOfFirst { it.start > freed.start }
        if (insertAt < 0) insertAt = free.size
        free.add(insertAt, freed)

        if (insertAt > 0) {
            val previous = free[insertAt - 1]
            if (previous.start + previous.length == freed.start) {
                previous.length += freed.length
                free.removeAt(insertAt)
                insertAt--
            }
        }
        if (insertAt + 1 < free.size) {
            val current = free[insertAt]
            val next = free[insertAt + 1]
            if (current.start + current.length == next.start) {
                current.length += next.length
                free.removeAt(insertAt + 1)
            }
        }
    }

    val res02 = checksum(moved)

    println("Part 1 answer: $res01")
    println("Part 2 answer: $res02")
}
