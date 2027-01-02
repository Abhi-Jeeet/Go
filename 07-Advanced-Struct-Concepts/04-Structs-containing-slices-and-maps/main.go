package main
import "fmt"

type Model struct{
	Name string
	Available bool
	Capabilities []string
	Parameters map[string]string

}

func main(){
	model := Model{
		Name: "llama",
		Available: true,
		Capabilities: []string{
			"chat",
			"completion",
			"streaming",
		},
		Parameters: map[string]string{
			"temperature":"0.7",
			"top_p":"0.9",
		},
	}
	fmt.Println(model.Name);
	fmt.Println(model.Capabilities[0]);
	fmt.Println(model.Parameters["temperature"]);

	//appending capabilities (slice) and parameters(map)
	model.Capabilities = append(model.Capabilities, "video");
	fmt.Println(model.Capabilities[3]);
	model.Parameters["top_p"] = "1.0";
	fmt.Println(model.Parameters["top_p"]);
}