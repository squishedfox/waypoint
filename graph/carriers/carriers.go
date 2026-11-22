package carriers

import "github.com/graphql-go/graphql"

// TODO:
// 	- allow for creating a carrier per mode or sometimes persona
// 		- Truck
// 		- 3PL
// 		- Ocean
// 		- Air
// 		- Rail

// Object gets the root object that should be appended to the main schema Object
// in a monolith architecture.
func Carriers() *graphql.Object {
	obj := graphql.NewObject(graphql.ObjectConfig{
		Name: "list",
		Fields: graphql.Fields{
			"list": &graphql.Field{
				Name: "hello",
				Type: graphql.String,
				Resolve: func(p graphql.ResolveParams) (any, error) {
					return "world", nil
				},
			},
		},
	})
	return obj
}
