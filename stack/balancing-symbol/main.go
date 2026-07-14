/*
TestIsExpressionBalanced tests solution(s) with the following signature and problem description:

	func IsExpressionBalanced(s string) bool

Given a set of symbols including []{}(), determine if the input is is balanced or not.

For example {{(}} is not balanced because there is no closing `)` while {{()}} is balanced.
*/

package main
import "fmt"

// [[{}]() --> True 

// var symbols (map) , stack 
// Map returns 2 values --> val(type) , okay(bool)
var (
	symbols = map[rune]rune {
		'[':']',
		'{':'}',
		'(':')',	
}
	stack []rune
)

func TestIsExpression (s string )bool {
	stack = []rune {}
	if s==""{
		return true}
	for _ , c := range s {
		if _ , ok := symbols[c];ok {
			push(c) 
			continue 
		}
		// Stack len ==0 
		if len(stack)==0 {
			fmt.Println("This is a valid expression")
			return false // many closers*	
		}

		lastOpener := pop()
		if symbols[lastOpener]!=c {
			return false // Opener / closer not matching 
		}

		}
	return len(stack)==0
}

func push (a rune) {
	stack = append(stack , a) 
}

func pop ()rune {
	tmp := stack[len(stack)-1]
	stack = stack[:len(stack)-1]
	return tmp 
}

func main () {
	if TestIsExpression("[]{[]}"){
	fmt.Print("Valid")
}	else{fmt.Print("Invalid")} 




}
