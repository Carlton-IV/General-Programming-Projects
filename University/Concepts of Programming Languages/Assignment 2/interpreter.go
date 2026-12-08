package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	println()
	in := bufio.NewReader(os.Stdin)
	proceed := true
	for proceed {
		fmt.Print("> ")
		phrase, _ := in.ReadString('\n')
		proceed = phrase != "\n"
		if proceed {
			fmt.Println(parser(phrase))
		}
	}
}

func scanner(phrase string) ([]string, bool) {
	invalidUnits := ""
	arr := splitString(phrase, []rune{'@', 'x', '!'})
	if len(arr) == 0 {
		invalidUnits = " [] "
	}
	for _, x := range arr {
		for _, y := range x {
			switch y {
			case '@', 'x', '!':
			default:
				a, err := strconv.Atoi(string(y))

				if err != nil || a < 0 {
					invalidUnits += " " + string(y) + ","
				}
			}
		}
	}
	if len(invalidUnits) != 0 {
		if (" " + strings.Join(strings.Split(strings.Join(arr, ""), ""), ", ") + ",") == invalidUnits {
			arr = []string{("“" + phrase[:len(phrase)-1] + "” is not an expression")}
		} else {
			arr = []string{("“" + phrase[:len(phrase)-1] + "” contains invalid lexemes" + invalidUnits[:len(invalidUnits)-1]) + " and thus is not an expression."}
		}
	}
	return arr, len(invalidUnits) != 0
}

func parser(phrase string) string {
	scanned, err := scanner(phrase)
	result := strings.Join(scanned, "")
	input := make([]string, len(scanned))
	copy(input, scanned)
	if !err {
		result = parserRecursive(scanned, 0)
		switch result {
		case "<Exp>":
			result = interpret(input)
		default:
			result = "“" + phrase[:len(phrase)-1] + "” is not an expression"
		}
	}
	return result
}

func parserRecursive(phrase []string, iter int) string {
	parsed := " "
	for i := len(phrase) - 1; i >= 0; i-- {

		if i == 0 || i == len(phrase)-1 {
			switch phrase[i] {
			case "@", "x":
				return ""
			}
		}

		switch phrase[i] {
		case "@":
			if phrase[i-1] == "<Term>" && phrase[i+1] == "<Exp>" {
				//println(strings.Join(phrase, " "))
				phrase[i-1], phrase[i], phrase[i+1] = "<Exp>", "", ""
				i--
			}
		case "x":
			if phrase[i-1] == "<Number>" && phrase[i+1] == "<Term>" {
				//println(strings.Join(phrase, " "))
				phrase[i-1], phrase[i], phrase[i+1] = "<Term>", "", ""
				i--
			}
		case "!":
			if phrase[i+1] == "<Integer>" {
				phrase[i], phrase[i+1] = "!<Integer>", ""
			}
		case "<Integer>", "!<Integer>":
			phrase[i] = "<Number>"
		case "<Number>":
			phrase[i] = "<Term>"
		case "<Term>":
			phrase[i] = "<Exp>"
		default:
			_, err := strconv.Atoi(phrase[i])
			if err != nil {
				phrase = []string{"Fail"}
				i = -1
			} else {
				phrase[i] = "<Integer>"
			}
		}
	}
	phrase = strings.Fields(strings.Join(phrase, " "))
	parsed = strings.Join(phrase, " ")
	//println(parsed)
	if parsed == "<Exp>" || parsed == "Fail" || parsed == "" {
		return parsed
	}
	return parserRecursive(phrase, 1)
}

func interpret(input []string) string {
	splittingRunes := []rune{'@', 'x', '!'}
	for len(input) != 1 {
		operatorIndex := 0
		operatorPriority := -1 //higher is better
		for i, x := range input {
			switch x {
			case "!":
				if operatorPriority < 3 {
					operatorPriority, operatorIndex = 3, i
				}
			case "x":
				if operatorPriority < 2 {
					operatorPriority, operatorIndex = 2, i
				}
			case "@":
				if operatorPriority < 1 {
					operatorPriority, operatorIndex = 1, i
				}
			}
		}
		switch input[operatorIndex] {
		case "!":
			a, _ := strconv.Atoi(input[operatorIndex+1])
			input[operatorIndex], input[operatorIndex+1] = strconv.Itoa(a*-1), ""
			input = splitString(strings.Join(input, ""), splittingRunes)
		case "x":
			a, _ := strconv.Atoi(input[operatorIndex-1])
			b, _ := strconv.Atoi(input[operatorIndex+1])
			input[operatorIndex-1], input[operatorIndex], input[operatorIndex+1] = strconv.Itoa(a*b), "", ""
			input = splitString(strings.Join(input, ""), splittingRunes)

		case "@":
			a, _ := strconv.Atoi(input[operatorIndex-1])
			b, _ := strconv.Atoi(input[operatorIndex+1])
			input[operatorIndex-1], input[operatorIndex], input[operatorIndex+1] = strconv.Itoa(a+b), "", ""
			input = splitString(strings.Join(input, ""), splittingRunes)
		}
	}
	return strings.Join(input, "")
}

func splitString(phrase string, split []rune) []string {
	phraseArr := strings.Fields(phrase)
	phrase = strings.Join(phraseArr, "")
	arr := []string{}
	j := 0
	for i, x := range phrase {
		for _, y := range split {
			if x == y {
				if i != j {
					arr = append(arr, phrase[j:i])
				}
				j = i + 1
				arr = append(arr, phrase[i:i+1])
			}
		}
	}
	arr = append(arr, phrase[j:])
	return arr
}
