package graphql_test

import (
	"encoding/json"
	"fmt"

	"github.com/gql-go/graphql"
)

func ExampleObject() {
	address := graphql.NewObject(graphql.ObjectConfig{
		Name: "Address",
		Fields: graphql.Fields{
			"street": {Type: graphql.String},
			"number": {Type: graphql.Int},
			"formatted": {
				Type: graphql.String,
				Resolve: func(p graphql.ResolveParams) (any, error) {
					value := p.Source.(map[string]any)
					return fmt.Sprintf("%d %s", value["number"], value["street"]), nil
				},
			},
		},
	})
	query := graphql.NewObject(graphql.ObjectConfig{
		Name:   "Query",
		Fields: graphql.Fields{"address": {Type: address}},
	})
	schema, err := graphql.NewSchema(graphql.SchemaConfig{Query: query})
	if err != nil {
		fmt.Println(err)
		return
	}
	result := graphql.Do(graphql.Params{
		Schema:        schema,
		RequestString: `{ address { formatted } }`,
		RootObject:    map[string]any{"address": map[string]any{"number": 12, "street": "Main St"}},
	})
	out, _ := json.Marshal(result)
	fmt.Println(string(out))
	// Output:
	// {"data":{"address":{"formatted":"12 Main St"}}}
}

func ExampleObject_recursive() {
	var person *graphql.Object
	person = graphql.NewObject(graphql.ObjectConfig{
		Name: "Person",
		Fields: graphql.FieldsThunk(func() graphql.Fields {
			return graphql.Fields{
				"name":       {Type: graphql.String},
				"bestFriend": {Type: person},
			}
		}),
	})

	fmt.Println(person.Fields()["bestFriend"].Type.Name())
	// Output: Person
}

func ExampleUnion() {
	type dog struct{ Name string }
	type cat struct{ Name string }

	dogType := graphql.NewObject(graphql.ObjectConfig{
		Name:   "Dog",
		Fields: graphql.Fields{"name": {Type: graphql.String}},
	})
	catType := graphql.NewObject(graphql.ObjectConfig{
		Name:   "Cat",
		Fields: graphql.Fields{"name": {Type: graphql.String}},
	})
	petType := graphql.NewUnion(graphql.UnionConfig{
		Name:  "Pet",
		Types: []*graphql.Object{dogType, catType},
		ResolveType: func(p graphql.ResolveTypeParams) *graphql.Object {
			switch p.Value.(type) {
			case dog:
				return dogType
			case cat:
				return catType
			default:
				return nil
			}
		},
	})
	query := graphql.NewObject(graphql.ObjectConfig{
		Name:   "Query",
		Fields: graphql.Fields{"pets": {Type: graphql.NewList(petType)}},
	})
	schema, err := graphql.NewSchema(graphql.SchemaConfig{Query: query})
	if err != nil {
		fmt.Println(err)
		return
	}
	result := graphql.Do(graphql.Params{
		Schema:        schema,
		RequestString: `{ pets { __typename ... on Dog { name } ... on Cat { name } } }`,
		RootObject:    map[string]any{"pets": []any{dog{"Rex"}, cat{"Milo"}}},
	})
	out, _ := json.Marshal(result)
	fmt.Println(string(out))
	// Output:
	// {"data":{"pets":[{"__typename":"Dog","name":"Rex"},{"__typename":"Cat","name":"Milo"}]}}
}
