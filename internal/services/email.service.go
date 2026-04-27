package services

import (
    "fmt"
    "net/smtp"
    "os"
)

func SendOTPEmail(to string, otp string) error {
    from := os.Getenv("SMTP_USER")
    password := os.Getenv("SMTP_PASS")
    smtpHost := os.Getenv("SMTP_HOST")
    smtpPort := os.Getenv("SMTP_PORT") || 465

    msg := []byte(fmt.Sprintf(
        "Subject: Your OTP Code\n\nYour OTP is: %s\nIt expires in 5 minutes.",
        otp,
    ))

    auth := smtp.PlainAuth("", from, password, smtpHost)

    return smtp.SendMail(
        smtpHost+":"+smtpPort,
        auth,
        from,
        []string{to},
        msg,
    )
}