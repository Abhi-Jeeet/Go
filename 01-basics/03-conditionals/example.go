package main
import "fmt"

func example(){
	modelName := "ollama";
	isAvailable := false;

	if(isAvailable){
		fmt.Println("using",modelName);
	}else{
		fmt.Println("Model not available, selecting fallback");
	}
}