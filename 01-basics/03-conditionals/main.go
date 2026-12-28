package main
import "fmt"

func main(){
	requestCount:=10;

	if (requestCount > 100){
		fmt.Println("High Traffic")
	}else if (requestCount > 50){
		fmt.Println("Moderate Traffic")
	}else {
		fmt.Println("Low Traffic")
	}
	example();
}
