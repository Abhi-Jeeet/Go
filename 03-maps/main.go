package main

import "fmt"

func main(){
	models:=map[string]bool{
		"qwen" : true,  // key : value
		"llama" : true,
		"phi" : false,

	}
	fmt.Println(models["qwen"])
	fmt.Println(models["phi"])

	//adding a new models
	models["gemma"] = true;
	fmt.Println(models["gemma"]);

	//delete models
	delete(models, "phi");

	//checking whether the key exists or not
	status, exists := models["llama"] //value, ok := someMap[key]
	if(exists){
		fmt.Println("Model status", status)
	}else{
		fmt.Println("Model not found")
	}


}