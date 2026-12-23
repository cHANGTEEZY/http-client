package main

import (
	"net/url"
)

func newParsedURL(urlString string) ParsedURL {
	parsedUrl, err := url.Parse(urlString)
	if err != nil {
		return ParsedURL{
		}
	}

 	password, _ :=	parsedUrl.User.Password()

  //? example
  //? https://alice:secret123@www.google.com:443/search?q=golang#top
	return ParsedURL{
		protocol: parsedUrl.Scheme, // https
		username: parsedUrl.User.Username(), //alice
		password: password, //secret123
		hostname: parsedUrl.Hostname(), //google.com
		port:     parsedUrl.Port(), //443
		pathname: parsedUrl.Path, //search
		search:   parsedUrl.RawQuery, //q=golang
		hash:     parsedUrl.Fragment, //top
	}
}
