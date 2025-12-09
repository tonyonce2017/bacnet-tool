package main

type Upload struct {
	DeviceName string     `json:"device_name"`
	Properties []Property `json:"properties"`
}

type Property struct {
	Name  string      `json:"name"`
	Value interface{} `json:"value"`
}
