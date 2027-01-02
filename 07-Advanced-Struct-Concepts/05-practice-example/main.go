package main;
import (
	"fmt";
	"encoding/json"
)

type Provider struct{
	Name string `json:"name"`
	BaseUrl string `json:"base_url"`
}

type Model struct{
	Name string `json:"name"`
	Available bool `json:"available"`
	ContextSize int	`json:"context_size"`
	Capabilities []string `json:"capabilities"`
	Provider Provider	`json:"provider"`
}

func main(){
	model :=Model{
		Name: "llama",
		Available: true,
		ContextSize: 1234,
		Capabilities: []string{
			"chat",
			"Streaming",
		},
		Provider: Provider{
			Name: "ollama",
			BaseUrl: "http://localhost:8080",
		},
	}

	data, err := json.MarshalIndent(model," "," ")
	if (err!=nil){
		fmt.Println("Json error:", err)
		return
	}
	fmt.Println(string(data));
}