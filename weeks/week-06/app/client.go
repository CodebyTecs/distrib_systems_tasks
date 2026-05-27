package main

import (
	"context"
	"fmt"

	"github.com/hasura/go-graphql-client"
)

func main() {
	client := graphql.NewClient("https://example.com/graphql", nil)

	var mutation struct {
		Task struct {
			Name string
			ID   string
		} `graphql:"task(id: $id)"`
	}
	mutation.Task.Name = "testName"
	variables := map[string]interface{}{"id": "123"}
	err := client.Mutate(context.Background(), &mutation, variables)
	if err != nil {
		fmt.Errorf("Mutation error: %s", err)
	}
	fmt.Println("Mutation requested:", mutation.Task.Name)

	var query struct {
		Task struct {
			Name string
			ID   string
		} `graphql:"task(id: $id)"`
	}

	err = client.Query(context.Background(), &query, variables)
	if err != nil {
		fmt.Errorf("Query error: %s", err)
	}
	fmt.Println("Query requested:", mutation.Task.Name)
}
