package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	if len(dataset) == 0 {
		log.Println("len(dataset) == 0")
		return
	}
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			log.Println(err)

		}
	}
	str, err := dp.ActionInfo()
	if err != nil {
		log.Println(err)
	}
	fmt.Println(str)
}
