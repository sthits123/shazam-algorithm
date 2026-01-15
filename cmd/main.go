package main

import(
	"fmt"
	"os"
)

func main(){
	
	if len(os.Args) < 2 {
		fmt.Println("Expected at least one argument of the following: 'find', 'download', 'save', 'erase', 'serve'")
		fmt.Println("Example: go run main.go <argument>")
        os.Exit(1)
	}
    switch os.Args[1] {
	case "download":
		if len(os.Args) < 3 {
			fmt.Println("Expected URL after 'download'.")
			fmt.Println("Example: go run main.go download <spotify_url>")
			os.Exit(1)
		}
		url := os.Args[2]
        fmt.Println(url)
	case "search":
		if len(os.Args) < 3 {
			fmt.Println("Expected path after 'search'.")
			fmt.Println("Example: go run main.go search path/of/*.wav")
			os.Exit(1)
		}
		path := os.Args[2]
		fmt.Print(path)
	}
}