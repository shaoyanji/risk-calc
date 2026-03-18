# swirl_fn.nu - Swirl Engine Function (Minimal)

def calc-area [points] {
 # Ensure it's a list
 let pts = if ($points | describe) == "record" { [$points] } else { $points }
 
 # Close loop
 let first = ($pts | first)
 let closed = ($pts | append $first)
 let n = ($closed | length)
 
 # Calculate sum
 let mut sum = 0.0
 for i in (0..($n - 2)) {
 let c = ($closed | get $i)
 let nx = ($closed | get ($i + 1))
 $sum = ($sum + (($c.x * $nx.y) - ($nx.x * $c.y)))
 }
 
 (($sum | math abs) * 0.5)
}
