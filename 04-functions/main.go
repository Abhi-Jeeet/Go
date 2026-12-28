package main
import "fmt"

func greet(){
	fmt.Println("Hello Abhijeet")
}
//function with parameters
func greetme(name string){
	fmt.Println("Hello", name);
}

//function with return values
func add(a int , b int) int{
	return a+b;
}

//multiple return values
func getModelStatus(model string) (bool, string){
	if (model) == "llama"{
		return true, "Model Available"
	}else{
		return false, "Model Unavailable"
	}
}

func main(){
	greet()
	greetme("Mohan")
	result :=  add(10,20);
	fmt.Println(result);

	available, message := getModelStatus("llama");
	fmt.Println(available)
	fmt.Println(message)

}