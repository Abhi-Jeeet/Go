package models

type Models struct{
	Name string //started with Capital Letter  - can be exported 
	Available bool
	secret string // Started with small letter - cannot be exported.
}