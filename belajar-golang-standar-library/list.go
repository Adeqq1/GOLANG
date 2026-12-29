package main

import (
    "fmt"
    "container/list"
)

func main() {
    var data *list.List = list.New()

    data.PushBack("Ade")
    data.PushBack("Rifqy")
    data.PushBack("Aulian")

    var head *list.Element = data.Front()
    fmt.Println(head.Value) // Ade

    next := head.Next() // Rifqy
    fmt.Println(next.Value)

    next = next.Next() // Aulian
    fmt.Println(next.Value)

    for e := data.Front(); e != nil; e= e.Next(){
        fmt.Println(e.Value)  
    }
}