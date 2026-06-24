package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	Actioninfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Printf("Parsing error for data '%s': %v\n", data, err)
			continue
		}
		info, err := dp.Actioninfo()
		if err != nil {
			log.Printf("Error generating information for activity: %v\n", err)
			continue
		}
		fmt.Println(info)
	}
}
