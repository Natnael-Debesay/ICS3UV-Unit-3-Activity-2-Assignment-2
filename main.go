// Author: Natnael Debesay
// Version: 1.0.0
// Date: 2025-11-24
// Fileoverview: This program converts cents to dollars.

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// variables
	var centsString string
	var dollars float64
var centsInt int

	reader := bufio.NewReader(os.Stdin)

	// input
	fmt.Print("Amount in cents: ")
	centsString, _ = reader.ReadString('\n')
	centsString = strings.TrimSpace(centsString)

	centsInt, _ = strconv.Atoi(centsString)

	// process
	dollars = float64(centsInt) / 100.0
	
	// output
	fmt.Println()
	fmt.Printf("The amount in dollars is: $%.2f!\n", dollars)

	fmt.Println("\nDone.")
}