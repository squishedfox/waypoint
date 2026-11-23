package carriers

import (
	"github.com/graphql-go/graphql"
)

// TODO:
// 	- allow for creating a carrier per mode or sometimes persona
// 		- Truck
// 		- 3PL
// 		- Ocean
// 		- Air
// 		- Rail

// List gets the list type for when a user or system is querying to fetch a list of carriers
// Query fields
//   - count: int
func List() *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{
		Name: "CarrierList",
		Fields: graphql.Fields{
			"count": &graphql.Field{
				Name: "count",
				Type: graphql.Int,
			},
			"page": &graphql.Field{
				Name: "count",
				Type: graphql.Int,
			},
			"limit": &graphql.Field{
				Name: "count",
				Type: graphql.Int,
			},
			"data": &graphql.Field{
				Name: "data",
				Type: graphql.NewList(graphql.NewObject(graphql.ObjectConfig{
					Name: "CarrierListItem",
					Fields: graphql.Fields{
						"id": &graphql.Field{
							Type: graphql.String,
						},
					},
				})),
			},
		},
	})
}
