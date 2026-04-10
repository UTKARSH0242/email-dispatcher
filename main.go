package main

import (
	"bytes"
	"fmt"
	"html/template"
	"sync"
)

type Recipient struct {
	Name  string
	Email string
}

func main() {
	// fmt.Println("Lets learn about email dispatcher")
	recipientChannel := make(chan Recipient)
	go func() {
		err := loadRecipients("./users_indian.csv", recipientChannel)
		if err != nil {
			fmt.Println("Error:", err)
		}

	}()
	var wg sync.WaitGroup
	workerCount := 5
	wg.Add(1)
	for i := 1; i <= workerCount; i++ {
		go emailWorker(i, recipientChannel, &wg)
	}

	wg.Wait()

	// time.Sleep(3 * time.Second)

}

func executeTemplate(recipient Recipient) (string, error) {
	t, err := template.ParseFiles("email.tmpl")
	if err != nil {
		return "", err
	}
	var tpl bytes.Buffer
	err = t.Execute(&tpl, recipient)
	if err != nil {
		return "", err
	}
	return tpl.String(), nil
}
