package auth

import (
	"errors"
	"net/http"
	"strings"
)

func Getapikey(header http.Header) (string,error) {
	val:=header.Get("Authorization")
	if val==""{
		return "",errors.New("no info found")
	}
	vals:=strings.Split(val, " ")
	if len(vals)!=2{
		return "",errors.New("malformed auth header")
	}
	if vals[0]!="ApiKey"{
		return "",errors.New("malforned auth header")
	}
	return vals[1],nil
}