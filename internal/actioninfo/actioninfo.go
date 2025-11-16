package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(data string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for num, value := range dataset {
		err := dp.Parse(value)
		if err != nil {
			log.Printf("data parse error (string %d): %v", num+1, err)

			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Action parse error (string %d): %v", num+1, err)
			continue
		}
		fmt.Println(info)
	}
}
