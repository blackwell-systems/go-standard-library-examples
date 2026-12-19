package settings

import "fmt"

// tag::initialization[]
var label = makeLabel()
var prefix = initializePrefix()

func initializePrefix() string {
	fmt.Println("settings prefix")
	return "ready"
}

func makeLabel() string {
	fmt.Println("settings label")
	return prefix + ":report"
}

func init() {
	fmt.Println("settings init:", label)
}

func Label() string {
	return label
}

// end::initialization[]
