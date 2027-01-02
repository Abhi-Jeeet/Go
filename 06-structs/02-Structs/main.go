package main
import "fmt"

type Model struct{
	Name string;
	Available bool;
}
//pass by value -> copy
func updateModel(model Model){
	model.Available = false;
	fmt.Println("Inside Function", model.Available);
}

func main(){
	model :=Model{
		Name : "llama",
		Available : true,
	}
	fmt.Println("Outside Function", model.Available);
	updateModel(model);
}
