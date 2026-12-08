package main
import ("fmt"
	"example.com/greetings"
	"log")

func main() {
	// fmt.Println("Hello, World");
	// fmt.Println(quote.Go());
	log.SetPrefix("greetings: ");
	log.SetFlags(0);
	
	message,err := greetings.Hello("Rohan");
	if(err != nil) {
		log.Fatal(err);
	}
	fmt.Println(message);
	
	names := []string{
		"John Doe",
		"Rohan Pathak",
		"Jane Smith",
	};

	greetings,err := greetings.Hellos(names);

	if err != nil {
		log.Fatal(err);
	}
	fmt.
		Println(greetings);
	
	
}