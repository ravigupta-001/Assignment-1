package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

func getData(data interface{}) {

	v := reflect.ValueOf(data)
	// type of the current stream
	switch v.Kind() {
	case reflect.Map:
		for _, value := range v.MapKeys() {
			getData(v.MapIndex(value).Interface())
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			getData(v.Index(i).Interface())
		}

	default:
		fmt.Printf(
			"Data present of type %T and value is %v\n",
			v.Interface(),
			v.Interface(),
		)
	}

}

func main() {

	APIresponse := `
	{
		"name" : "Tolexo Online Pvt. Ltd",
		"age_in_years" : 8.5,
		"origin" : "Noida",
		"head_office" : "Noida, Uttar Pradesh",
		"address" : [
		{
		"street" : "91 Springboard",
		"landmark" : "Axis Bank",
		"city" : "Noida",
		"pincode" : 201301,
		"state" : "Uttar Pradesh"
		},
		{
		"street" : "91 Springboard",
		"landmark" : "Axis Bank",
		"city" : "Noida",
		"pincode" : 201301,
		"state" : "Uttar Pradesh"
		}
		],
		"sponsers" : {
		"name" : "One"
		},
		"revenue" : "19.8 million$",
		"no_of_employee" : 630,
		"str_text" : ["one","two"],
		"int_text" : [1,3,4]
	}`
	var jsonData map[string]interface{}
	// fmt.Println([]byte(APIresponse))
	err := json.Unmarshal([]byte(APIresponse), &jsonData)

	if err != nil {
		panic(err)
	}
	// prettyJSON, err := json.MarshalIndent(jsonData, "", "  ")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(string(prettyJSON))
	getData(jsonData)
}
