package msp

import (
	"fmt"
	"log"
	"msp/internal/domain"

	"google.golang.org/protobuf/proto"
)

func main() {
	// domain layer
	newUser := &domain.User{
		Name: "Alice",
		Age:  17,
	}

	// serialization
	data, err := proto.Marshal(newUser)
	if err != nil {
		log.Fatal("Marshaling error: ", err)
	}

	// deserialization
	newUser2 := &domain.User{}
	err = proto.Unmarshal(data, newUser2)
	if err != nil {
		log.Fatal("Unmarshaling error: ", err)
	}

	fmt.Println(newUser.Name, newUser.Age, newUser2.Name, newUser2.Age)
}
