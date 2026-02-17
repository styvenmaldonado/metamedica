package main

import (
	"fmt"
	"reflect"

	"github.com/aws/aws-lambda-go/events"
)

func main() {
	t := reflect.TypeOf(events.DynamoDBAttributeValue{})
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fmt.Printf("Field: %s, Type: %s\n", field.Name, field.Type)
	}
}
