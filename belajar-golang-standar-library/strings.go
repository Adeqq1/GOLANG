package main

import (
    "fmt"
    "strings"
)

func main() {
    fmt.Println(strings.Contains("Ade Rifqy", "Ade"))
    fmt.Println(strings.Split("Ade Rifqy", ""))
    fmt.Println(strings.ToLower("Ade Rifqy"))
    fmt.Println(strings.ToUpper("Ade Rifqy"))
    fmt.Println(strings.Trim("                    Ade Rifqy         ", " "))
    fmt.Println(strings.ReplaceAll("Ade Rifqy Ade Rifqy", "Ade", "Budi"))
}