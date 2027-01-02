package main
import "fmt"

type Provider struct{
	Name string
	BaseUrl string
}

type Model struct{
	Name string
	Available bool
	ContextSize int
	Provider Provider
}

func (m Model) printInfo(){
	fmt.Println("Model Name", m.Name);
	fmt.Println("Model Available", m.Available);
	fmt.Println("Model ContextSize", m.ContextSize);
	fmt.Println("Model ProviderName", m.Provider.Name);
	fmt.Println("Model BaseURL", m.Provider.BaseUrl);
}

func (m *Model) setAvailability(status bool){
	m.Available = status;
}

func main(){
	llama := Model{
		Name: "llama",
		Available:true,
		ContextSize: 500,
		Provider: Provider{
			Name: "ollama",
			BaseUrl: "http:localhost",
		},
	}
	llama.printInfo()
	llama.setAvailability(false);
	fmt.Println(llama.Available);



}