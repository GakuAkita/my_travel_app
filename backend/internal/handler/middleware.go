package handler

import "net/http"

func HandlerTimeout() {}

// Get, Post and Delete build the arguments for mux.HandleFunc:
//
//	mux.HandleFunc(handler.Post("/signup", authHandler.SignUp))
func Get(url string, h http.HandlerFunc) (string, http.HandlerFunc) {
	return buildPattern(http.MethodGet, url, h)
}

func Post(url string, h http.HandlerFunc) (string, http.HandlerFunc) {
	return buildPattern(http.MethodPost, url, h)
}

func Delete(url string, h http.HandlerFunc) (string, http.HandlerFunc) {
	return buildPattern(http.MethodDelete, url, h)
}

func buildPattern(method, url string, h http.HandlerFunc) (string, http.HandlerFunc) {
	return method + " " + url, h
}
