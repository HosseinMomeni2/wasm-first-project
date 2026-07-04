package main

import (
	"strconv"
	"syscall/js"
)

func main() {
	// Get the document and find an element
	document := js.Global().Get("document")
	output := document.Call("getElementById", "output")
	input := document.Call("getElementById", "input")
	submitBtn := document.Call("getElementById", "submitBtn")
	result := document.Call("getElementById", "result")
	sum_show := document.Call("getElementById", "sum")

	sum := 0

	handleClick := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		// output.Set("innerHTML", "dbg")

		inputValue := input.Get("value").String()
		i, err := strconv.Atoi(inputValue)
		if err != nil {
			// ... handle error
			panic(err)
		}
		sum += i
		result.Set("innerHTML", "You typed: "+inputValue)
		sum_show.Set("innerHTML", sum)
		input.Set("value", "")

		return nil
	})
	defer handleClick.Release() // Clean up to prevent memory leaks???

	submitBtn.Call("addEventListener", "click", handleClick)

	// Set the content
	output.Set("innerHTML", "hello wasm! (from Go)")

	// Keep the program running
	select {}
}
