package common

import "github.com/graphql-go/graphql"

var (
	LimitArgConfig = graphql.ArgumentConfig{
		Type:         graphql.Int,
		DefaultValue: 10,
		Description:  "total number of records to be returned from query",
	}
	PageArgConfig = graphql.ArgumentConfig{
		Type:         graphql.Int,
		DefaultValue: 0,
		Description:  "0 based index to be returned multiplied by limit",
	}
)
