package main

type BacnetDevice struct {
	DeviceName     string         `json:"device_name"`
	DeviceInstance int            `json:"device_instance"`
	Ip             string         `json:"ip"`
	Port           int            `json:"port"`
	Objects        []BacnetObject `json:"objects"`
}

type BacnetObject struct {
	ObjectType     string           `json:"object_type"`
	ObjectInstance uint             `json:"object_instance"`
	Properties     []BacnetProperty `json:"properties"`
}

type BacnetProperty struct {
	PropertyName string `json:"property_name"`
	PropertyType uint32 `json:"property_type"`
	ArrayIndex   uint32 `json:"array_index"`
	ValueType    string `json:"value_type"`
}
