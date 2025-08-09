package main

import "fmt"

func EarthToRoketin(h, m, s int) (int, int, int) {
    earthTotal := h*3600 + m*60 + s
    roketinTotal := earthTotal * (10*100*100) / (24*3600)

    rh := roketinTotal / (100 * 100)
    rm := (roketinTotal / 100) % 100
    rs := roketinTotal % 100

    return rh, rm, rs
}

func main() {
    var h, m, s int
    fmt.Scan(&h, &m, &s)

    rh, rm, rs := EarthToRoketin(h, m, s)
    fmt.Printf("%02d:%02d:%02d\n", rh, rm, rs)
}
