package main
import "fmt"

type Metadata struct{
	ID int
	Createdt string
}
type Model struct{
	Metadata
	Name string
	Available bool
}
type Provider struct{
	Metadata
	Name string
}

func main(){
	model:=Model{
		Metadata: Metadata{
			ID: 1,
			Createdt: "02-01-27",
		},
		Name: "Llama",
		Available: true,
	}

	fmt.Println(model.ID);
	fmt.Println(model.Name);
}