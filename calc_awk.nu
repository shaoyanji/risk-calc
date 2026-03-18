# calc_awk.nu - The Swirl Engine (via awk)
# Usage: echo '<json>' | nu calc_awk.nu
# Strategy: Nushell parses JSON, awk does the math (avoiding IR issues).

# Read JSON from stdin
let points = ($in | from json)

# Ensure list
let list_points = if ($points | describe) == "record" {
 [$points]
} else {
 $points
}

# Close loop
let first = ($list_points | first)
let closed = ($list_points | append $first)

# Format as "x y" lines for awk
let coords = ($closed | each { |p| "($p.x) ($p.y)" })

# Pass to awk for calculation
# We use 'do' to run a block, or just pipe to 'run' if available.
# In Nushell, we can use 'open' or 'run' to call external commands.
# Let's construct the awk command string.

# Create the input string for awk
let input_str = ($coords | str join "\n")

# Run awk
# The awk script: sum += x_i * y_{i+1} - x_{i+1} * y_i
# Then area = 0.5 * abs(sum)
let result = ($input_str | run awk '
BEGIN { sum = 0; prev_x = 0; prev_y = 0; first_x = 0; first_y = 0; n = 0 }
{
    x = $1
    y = $2
    if (n == 0) {
        first_x = x
        first_y = y
        prev_x = x
        prev_y = y
    } else {
        sum += (prev_x * y) - (x * prev_y)
        prev_x = x
        prev_y = y
    }
    n++
}
END {
    # Close the loop: last point to first point
    sum += (prev_x * first_y) - (first_x * prev_y)
    area = 0.5 * (sum < 0 ? -sum : sum)
    print area
}')

print $result
