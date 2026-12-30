package main

import "fmt"

func checkModel(models map[string]bool, name string){
	available, exists := models[name]
	if(exists && available){
		fmt.Println(name,"is Available");
	}else if(exists){
		fmt.Println(name, "is registered but unavailable")
	}else{
		fmt.Println(name, "is unavailable")
	}
}

func checkModelBool(models map[string]bool, name string)bool{
	available, exists := models[name]
	if(exists && available){
		return true;
	}else if(exists){
		return false;
	}else{
		return false;
	}
}

func main(){
	models :=map[string]bool{
		"llama" : true,
		"qwen" : true,
		"phi" : false,
	}
	
	checkModel(models,"phi")
	available := checkModelBool(models,"phi")
	fmt.Println(available)
	
	
	
}
