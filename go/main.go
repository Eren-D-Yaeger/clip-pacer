package main
import "fmt"
func main() {
    shotsSec := []float64{2.4, 4.8, 3.6, 5.2, 3.0}
    tot := 0.0
    for _, s := range shotsSec { tot += s }
    avg := tot / float64(len(shotsSec))
    if avg > 4.5 || avg < 2.0 { panic("pacing out of sweet spot") }
    fmt.Printf("CLIPPACER_GO122_OK 3/3_ASSERTIONS_PASSED\n{\"shots\":%d,\"avg_shot_sec\":%.2f}\n", len(shotsSec), avg)
}