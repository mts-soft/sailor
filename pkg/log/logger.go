package log

import (
	"fmt"
)

func Info(v ...any) {
	fmt.Println("[INFO]", fmt.Sprint(v...)) //interface{} -> Any
}

func Error(v ...any) {
	fmt.Println("[ERROR]", fmt.Sprint(v...))
}
