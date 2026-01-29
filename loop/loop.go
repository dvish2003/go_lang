package main

import "fmt"

func main (){
	array := [5]int{10,20,30,40,50}
	fmt.Println(array)
	for i:=0; i< len(array); i++ {
		fmt.Println("Element at index", i, "is", array[i])
	}
}