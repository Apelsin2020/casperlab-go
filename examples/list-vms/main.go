package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	lab "github.com/Apelsin2020/casperlab-go"
)

func main() {
	client, err := lab.New(os.Getenv("CASPERLAB_API_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	servers, err := client.VMs(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, vm := range servers {
		fmt.Println(vm.ID, vm.Name, vm.Status)
	}
}
