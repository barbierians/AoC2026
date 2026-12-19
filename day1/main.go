package main

import (
    "fmt"
    "os"
    "strings"
)

func readLines(filename string) []string {
    data, err := os.ReadFile(filename)
    if err != nil {
        panic(err)
    }

    text := strings.ReplaceAll(string(data), "\r\n", "\n")
    return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

func part1(lines []string) int {
    result := 0

    // Solve part 1 here

    return result
}

func part2(lines []string) int {
    result := 0

    // Solve part 2 here

    return result
}

func main() {
    lines := readLines("sample.txt")

    fmt.Println("Part 1:", part1(lines))
    fmt.Println("Part 2:", part2(lines))
}