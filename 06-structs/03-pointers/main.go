package main
import "fmt"

type Model struct{
	Name string;
	Available bool;
}

func updateModel(model *Model){
	model.Available = false;
	fmt.Println("Inside Function", model.Available);
}


func main(){
	number:=10;
	ptr:=&number;

	fmt.Println(number); //Gets the address of number
	fmt.Println(ptr);	//Stores the address
	fmt.Println(*ptr);	//Accesses the value at that address

	 llama := Model{
        Name:      "llama",
        Available: true,
    }

    updateModel(&llama)

    fmt.Println(llama.Available);
}