package graph

import (
	"github.com/graphql-go/graphql"
	"github.com/squishedfox/waypoint/database"
	"github.com/squishedfox/waypoint/graph/carriers"
)

// Schema attempts to parse the schema for all the models or panics if there is a parsing
// error for fetching the data attributes, resolvers, etc.
func Schema() *graphql.Schema {
	config := graphql.SchemaConfig{
		Query: graphql.NewObject(graphql.ObjectConfig{
			Name: "waypoint",
			Fields: graphql.Fields{
				"carriers": &graphql.Field{
					Name: "list",
					Type: carriers.List(),
					Resolve: func(p graphql.ResolveParams) (any, error) {
						val := struct {
							Count int           `json:"count"`
							Page  int           `json:"page"`
							Limit int           `json:"limit"`
							Data  []interface{} `json:"date"`
						}{
							Count: 0,
							Page:  0,
							Limit: 0,
							Data:  make([]interface{}, 0),
						}
						return val, nil
					},
					Args: graphql.FieldConfigArgument{
						"limit": &graphql.ArgumentConfig{
							Type:         graphql.Int,
							DefaultValue: 10,
						},
						"page": &graphql.ArgumentConfig{
							Type:         graphql.Int,
							DefaultValue: 0,
						},
					},
				},
				"status": &graphql.Field{
					Type: graphql.String,
					Resolve: func(p graphql.ResolveParams) (any, error) {
						conn, err := database.GetConnection(p.Context)
						if err != nil {
							return nil, err
						}
						err = conn.Ping(p.Context)
						if err != nil {
							return nil, err
						}
						return "OK", nil
					},
				},
			},
		}),
	}
	schema, err := graphql.NewSchema(config)
	if err != nil {
		panic(err)
	}
	return &schema
}
