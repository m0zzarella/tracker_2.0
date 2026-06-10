package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, dataString := range dataset {
		err := dp.Parse(dataString)
		if err != nil {
			log.Println("parsing error")
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Println("error in data generation")
			continue
		}
		fmt.Println(info)
	}
}
