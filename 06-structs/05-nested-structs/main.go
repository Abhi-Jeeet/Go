package main
import "fmt"

type Provider struct{
	Name string
	BaseURl string
}

type Model struct{
	Name string
	Available bool
	Provider Provider

}

func main(){
	model := Model{
		Name : "llama",
		Available:  true,
		Provider: Provider{
			Name: "ollama",
			BaseURl: "http://localhost:11434",
		},
	}

	fmt.Println(model.Name);
	fmt.Println(model.Available);
	fmt.Println(model.Provider.Name);
}