
/*
TestAddSliceOfTwoNumbers tests solution(s) with the following signature and problem description:

        AddTwoNumbers(num1, num2 []int) []int

A slice representation of a positive integer like 283 looks like {2,8,3}. Given two positive
integers represented in this format return their sum in the same format.

For example given {2,9} and {9,9,9}, return {1,0,2,8}.
Because 29+999=1028.
# github.com/amu67/me-dsa/array [github.com/amu67/me-dsa/array.test]
./add_slice_of_numbers.go:20:27: syntax error: unexpected --, expected := or = or comma
./add_slice_of_numbers.go:22:21: syntax error: unexpected newline, expected { after for clause
./add_slice_of_numbers.go:37:39: syntax error: unexpected ], expected operand
./add_slice_of_numbers.go:48:35: syntax error: unexpected {, expected type
./add_slice_of_numbers.go:49:13: syntax error: unexpected ) after top level declaration
FAIL	github.com/amu67/me-dsa/array [build failed]

*/
package array 

//  {2,9} and {9,9,9}, return {1,0,2,8}.

func AddSliceOfTwoNumbers( num1,num2  []int )[]int{
	num1,num2 = equalizeLenghts(num1,num2)
	carry := false
	for i:= len(num1)-1;i> -1;i--{
		num1[i] += num2[i]
		if carry{
			num1[i]++
			carry = false
		}
		if num1[i]>=10{
			num1[i]-=10
			carry = true
			}}
		if carry{
			 num1 = append([]int{1}, num1...)}	
	
		return num1
}

func equalizeLenghts(num1,num2 []int)([]int,[]int){
        diff := absDiff(len(num1), len(num2))
        zeros := make([]int, diff)
        if len(num2) > len(num1) {
                num1 = append(zeros, num1...)
        } else if len(num1) > len(num2) {
                num2 = append(zeros, num2...)
        }
        return num1, num2
}

func absDiff (a,b int) int{
	if a>b{
	return a-b}
		return b-a

}
