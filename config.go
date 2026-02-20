package main

type Config struct {
	nextUrl     string
	previousUrl string
	pokedex     map[string]Pokemon
	history     []string
}
