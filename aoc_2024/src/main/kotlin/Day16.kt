import java.util.PriorityQueue

fun main() {
    val grid = readInput("day_16")
    val (score, tiles) = bestPaths(grid)
    println("Part 1 answer: $score")
    println("Part 2 answer: $tiles")
}

private fun bestPaths(grid: List<String>): Pair<Int, Int> {
    val directions = listOf(0 to 1, 1 to 0, 0 to -1, -1 to 0)
    var startRow = 0
    var startCol = 0
    var endRow = 0
    var endCol = 0
    for (row in grid.indices) {
        for (col in grid[row].indices) {
            when (grid[row][col]) {
                'S' -> {
                    startRow = row
                    startCol = col
                }
                'E' -> {
                    endRow = row
                    endCol = col
                }
            }
        }
    }

    data class State(val row: Int, val col: Int, val dir: Int)

    val dist = HashMap<State, Int>()
    val queue = PriorityQueue(compareBy<Pair<Int, State>> { it.first })
    val start = State(startRow, startCol, 0)
    dist[start] = 0
    queue.add(0 to start)
    var best = Int.MAX_VALUE

    while (queue.isNotEmpty()) {
        val (cost, state) = queue.poll()
        if (cost > best) break
        if (cost != dist[state]) continue
        if (state.row == endRow && state.col == endCol) best = cost

        val (dRow, dCol) = directions[state.dir]
        val nextRow = state.row + dRow
        val nextCol = state.col + dCol
        if (grid[nextRow][nextCol] != '#') {
            val next = State(nextRow, nextCol, state.dir)
            val nextCost = cost + 1
            if (nextCost < dist.getOrDefault(next, Int.MAX_VALUE)) {
                dist[next] = nextCost
                queue.add(nextCost to next)
            }
        }
        for (turn in intArrayOf(-1, 1)) {
            val next = State(state.row, state.col, (state.dir + turn + 4) % 4)
            val nextCost = cost + 1000
            if (nextCost < dist.getOrDefault(next, Int.MAX_VALUE)) {
                dist[next] = nextCost
                queue.add(nextCost to next)
            }
        }
    }

    val tiles = mutableSetOf<Pair<Int, Int>>()
    val stack = ArrayDeque<State>()
    val seen = HashSet<State>()
    for (dir in directions.indices) {
        val end = State(endRow, endCol, dir)
        if (dist[end] == best) stack.add(end)
    }
    while (stack.isNotEmpty()) {
        val state = stack.removeLast()
        if (!seen.add(state)) continue
        tiles.add(state.row to state.col)

        val (dRow, dCol) = directions[state.dir]
        val stepped = State(state.row - dRow, state.col - dCol, state.dir)
        if (dist[stepped]?.let { it + 1 == dist[state] } == true) stack.add(stepped)
        for (turn in intArrayOf(-1, 1)) {
            val turned = State(state.row, state.col, (state.dir - turn + 4) % 4)
            if (dist[turned]?.let { it + 1000 == dist[state] } == true) stack.add(turned)
        }
    }
    return best to tiles.size
}
