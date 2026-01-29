package main


import "fmt"


func checkIsEligibale(age int) bool {
	if age >= 18 {
		return true
	} else {
		return false
	}
}

func printEligibility(result bool) {
	if (result == true) {
		fmt.Println("You are eligible to vote")
	} else {
		fmt.Println("You are not eligible to vote")
	}
}
func main() {

	age := 20
	result := checkIsEligibale(age)
    printEligibility(result)
    

}