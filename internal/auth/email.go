package auth

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"fmt"
	"html/template"
	"math/big"

	"github.com/anchoranger/harbour/internal/infrastructure/email"
	"github.com/anchoranger/harbour/internal/models"
)

//go:embed "one_time_code.html.tmpl"
var oneTimeCodeTemplate string

func GenerateSixDigitCode() (string, error) {
	code, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", code), nil
}

func SendOneTimeCodeEmail(emailClient email.EmailClient, emailAddress string, ctx models.OneTimeCodeEmailContext) error {
	tmpl, err := template.New("one_time_code_template").Parse(oneTimeCodeTemplate)
	if err != nil {
		return err
	}

	var output bytes.Buffer
	if err := tmpl.Execute(&output, ctx); err != nil {
		return err
	}

	recipients := []email.Address{{Name: ctx.Username, Email: emailAddress}}
	subject := fmt.Sprintf("Your one time code is %s", ctx.Code)
	return emailClient.SendMail(recipients, subject, "text/html", output.String())
}
