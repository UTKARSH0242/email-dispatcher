package main

import (
	"fmt"
	"log"
	"net/smtp"
	"sync"
	"time"
)

func emailWorker(id int, ch chan Recipient, wg *sync.WaitGroup) {
	defer wg.Done()
	for recipient := range ch {
		smtpHost := "localhost"
		smtpPort := "1025"
		// formattedMessage := fmt.Sprintf("To: %s\r\nSubject: Hello %s\r\n\r\nThis is a test email.\r\n", recipient.Email, recipient.Name)
		// msg := []byte(formattedMessage)
		msg, err := executeTemplate(recipient)
		if err != nil {
			fmt.Printf("worker %d: error executing template for %s: %v\n", id, recipient.Email, err)
			continue
		}
		fmt.Printf("worker %d: sending email to %s\n", id, recipient.Email)
		err = smtp.SendMail(smtpHost+":"+smtpPort, nil, "utkarshdubey0242@gmail.com", []string{recipient.Email}, []byte(msg))
		if err != nil {
			log.Fatal(err)
		}
		time.Sleep(50 * time.Millisecond)
		fmt.Printf("worker %d: sent email to %s\n", id, recipient.Email)

	}

}
