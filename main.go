// graphql-api-go: una API GraphQL de una biblioteca, con playground en el navegador.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/graphql-go/handler"
	"github.com/samuelcatalanz123/graphql-api-go/internal/api"
)

func main() {
	schema, err := api.NewSchema()
	if err != nil {
		log.Fatalf("no se pudo crear el esquema: %v", err)
	}

	// El handler sirve GraphQL y, con GraphiQL:true, un playground en el navegador.
	h := handler.New(&handler.Config{
		Schema:   &schema,
		Pretty:   true,
		GraphiQL: true,
	})

	mux := http.NewServeMux()
	mux.Handle("/graphql", h)

	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}
	log.Printf("🔵 GraphQL en http://localhost%s/graphql (ábrelo en el navegador para el playground)", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
