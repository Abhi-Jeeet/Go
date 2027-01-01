//A struct in Go is a way to group multiple related pieces of data into a single type.
package main
import "fmt"

type Model struct{
	Name string
	Provider string
	Available bool
	ContextSize int
}



//Struct with function
func printModel(model Model){
	fmt.Println("Name", model.Name);
	fmt.Println("Peovider", model.Provider);
}
func main(){
	model:=Model{
		Name : "llama",
		Provider : "ollama",
		Available:   true,
		ContextSize : 8192,
	}

	//Multiple models using a slice of structs
	models:=[]Model{

		{	Name : "llama",
			Provider : "ollama",
			Available : false,
			ContextSize: 8192,
		},
		{
			Name:         "qwen",
			Provider:     "ollama",
			Available:    true,
			ContextSize: 16384,
		},
	}
	//Changing the fields
	model.Available = false;
	model.Provider = "Local-Runtime";
	fmt.Println(model)

	//We can access individual fields using the dot (.) operator.
	fmt.Println(model.Name);
	fmt.Println(model.Provider);
	fmt.Println(model.Available);
	fmt.Println(model.ContextSize);
	printModel(model);

	//Iterating over Slice Struct
	for _, model := range models {
    fmt.Println(model.Name, model.Available)
}

}