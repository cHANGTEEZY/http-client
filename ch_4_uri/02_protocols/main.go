package main

func getMailtoLinkForEmail(email string) string {
	var mailToUrl string

	mailToUrl += "mailto:" + email

	return mailToUrl
}
