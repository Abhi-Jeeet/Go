package main
import (
	"fmt"
	"encoding/json"
)

	type Model struct{
		Name string `json:"name"`
		ContextSize int `json:"context_size"`
		Available bool	`json:"available"`
		SecretKey string `json:"-"` //SecretKey will not be included in JSON output
		Description string `json:"description,omitempty"` //If Description has its zero value (an empty string), it will be omitted from JSON output.
	}
	func main(){
		model:=Model{
			Name: "llama",
			ContextSize: 1289,
			Available: true,
		}
		data,err:=json.Marshal(model)
		if err != nil{
			fmt.Println("Error:", err)
			return
		}
		fmt.Println(string(data));
	}
