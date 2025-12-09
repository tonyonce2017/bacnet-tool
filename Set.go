package main

type Set struct {
	DeviceName string      `json:"device_name"`
	Property   string      `json:"property"`
	Value      interface{} `json:"value"`
}
