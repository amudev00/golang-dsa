package main 
//Singly LL
type node struct{
	val int 
	next *node 
}

var head *node

func main(){
	for i := 5 ; i>0 ; i--{
		addToFront (newNode(i))
	}
}
func newNode(val int) *node {
	return node{
		val: val,
	}
}

func addToFront(node *node) {
	if head != nil {
		node.next = head
	}
	head = node
}
