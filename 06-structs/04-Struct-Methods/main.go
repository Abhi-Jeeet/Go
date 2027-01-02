/*func isAvailable(model Model) bool{
	return model.available;
 }*/

 //New way

 /*
 func (m Model) isAvailable() bool{
 return m.available
 }

 - func: Function declaration.
- (m Model): Receiver.
- isAvailable: Method name.
- (): No additional parameters.
- bool: Return type.
 */



package main
import "fmt"

type Model struct{
	Name string;
	Available bool;

}
func (m Model) isAvailable() bool{
	return m.Available;
}
func (m Model) disable() {
	m.Available = false;
	
}

func main(){
	llama:=Model{
		Name: "llama",
		Available: true,
}

	fmt.Println(llama.isAvailable())
	llama.disable();
	fmt.Println(llama.Available);

}