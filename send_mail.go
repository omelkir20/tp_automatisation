package main
import (
	"fmt"
	"net/smtp"
)
func main() {
	smtpHost := "smtp.example.com"
	smtpPort := "587"
	user := "omelkirrebei22@gmail.com"
	pass := "password"
	to := "omelkirrb5@gmail.com"
	msg := []byte("To: " + to + "\r\nSubject: Alerte\r\n\r\nMessage d'alerte.\r\n")
	auth := smtp.PlainAuth("", user, pass, smtpHost)
	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, user, []string{to}, msg)
	if err != nil { fmt.Println("Erreur:", err); } else { fmt.Println("Email envoyé") }
}
