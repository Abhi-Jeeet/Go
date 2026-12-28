package main
import "fmt"

func arrays(){
	var models [3]string;
	models[0]= "llama";
	models[1] = "qwen";
	models[2] = "phi";

	
	fmt.Println(models);

	// iterating over arrays and slices
	for index, model:=range models{
		fmt.Println(index, model);
	}

}
func slices(){
	model := []string{"llama", "qwen", "phi"};
	fmt.Println(model);
	
	model = append(model, "gemma");
	fmt.Println(model);
	fmt.Println(len(model));
	fmt.Println(model[1]);

	// iterating over arrays and slices
	for index, model:=range model{
		fmt.Println(index, model);
	}
	for _, model:=range model{
		fmt.Println(model);
	}
}

func main(){
	arrays();
	slices();
}