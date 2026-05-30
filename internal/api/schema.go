// Package api define el esquema GraphQL de la biblioteca.
package api

import "github.com/graphql-go/graphql"

// Book es un libro de la biblioteca.
type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

// books son los datos (en memoria, para el ejemplo).
var books = []Book{
	{ID: 1, Title: "El Hobbit", Author: "J.R.R. Tolkien", Year: 1937},
	{ID: 2, Title: "Cien años de soledad", Author: "Gabriel García Márquez", Year: 1967},
	{ID: 3, Title: "Harry Potter y la piedra filosofal", Author: "J.K. Rowling", Year: 1997},
}

// bookType describe a GraphQL qué campos tiene un libro.
var bookType = graphql.NewObject(graphql.ObjectConfig{
	Name: "Book",
	Fields: graphql.Fields{
		"id":     &graphql.Field{Type: graphql.Int},
		"title":  &graphql.Field{Type: graphql.String},
		"author": &graphql.Field{Type: graphql.String},
		"year":   &graphql.Field{Type: graphql.Int},
	},
})

// queryType define las consultas que se pueden hacer.
var queryType = graphql.NewObject(graphql.ObjectConfig{
	Name: "Query",
	Fields: graphql.Fields{
		// books → la lista completa
		"books": &graphql.Field{
			Type: graphql.NewList(bookType),
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				return books, nil
			},
		},
		// book(id: 1) → un libro por su id
		"book": &graphql.Field{
			Type: bookType,
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				id, _ := p.Args["id"].(int)
				for _, b := range books {
					if b.ID == id {
						return b, nil
					}
				}
				return nil, nil // no encontrado
			},
		},
	},
})

// NewSchema construye el esquema GraphQL completo.
func NewSchema() (graphql.Schema, error) {
	return graphql.NewSchema(graphql.SchemaConfig{Query: queryType})
}
