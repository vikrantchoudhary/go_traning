package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func processInput(s string) {
	fmt.Println("Working with data ", s)
	defer func() {
		if r := recover(); r != nil {
			log.Printf("recovering in processing Input , %v", r)
			fmt.Println("Cleanup resouces after panic")
			panic(r)
		}
	}()
	if _, err := strconv.ParseInt(s, 10, 64); err != nil {
		panic(err)
	}
	fmt.Println("Processing input successfully: ", s)
}

func main3() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recoving from panic %v", r)
		}
	}()
	fmt.Println("Input a number")
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("failed to read stdin input : ", err)
		return
	}
	input = strings.Trim(input, "\n")
	fmt.Println("processing input : ", input)
	processInput(input)
	fmt.Println("Main function continue after processing")
}
