package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(data string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, strData := range dataset {
		err := dp.Parse(strData)
		if err != nil {
			log.Println("error of parsing", err)
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Println("error for take info", err)
		}
		fmt.Println(info)
	}
}
