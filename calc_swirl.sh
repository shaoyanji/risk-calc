#!/bin/sh
# calc_swirl.sh - The Swirl Engine (Pure Shell/Awk)
# Usage: echo '<json>' | ./calc_swirl.sh
# Dependencies: jq, awk

# Read JSON from stdin, extract x and y as "x y" lines
# Then pipe to awk for Green's Theorem (Shoelace Formula)
cat | jq -r '.[] | "\(.x) \(.y)"' | awk '
BEGIN {
    sum = 0
    n = 0
}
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
    printf "%.6f\n", area
}
'
