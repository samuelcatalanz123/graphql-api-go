package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/graphql-go/graphql"
)

// TestBooksQuery ejecuta una consulta GraphQL y comprueba que devuelve los libros.
func TestBooksQuery(t *testing.T) {
	schema, err := NewSchema()
	if err != nil {
		t.Fatalf("NewSchema: %v", err)
	}

	r := graphql.Do(graphql.Params{
		Schema:        schema,
		RequestString: `{ books { title author } }`,
	})
	if len(r.Errors) > 0 {
		t.Fatalf("la consulta dio errores: %v", r.Errors)
	}

	data, _ := json.Marshal(r.Data)
	if !strings.Contains(string(data), "El Hobbit") {
		t.Errorf("esperaba encontrar 'El Hobbit' en %s", data)
	}
}

// TestBookByID comprueba la consulta book(id: 2).
func TestBookByID(t *testing.T) {
	schema, _ := NewSchema()
	r := graphql.Do(graphql.Params{
		Schema:        schema,
		RequestString: `{ book(id: 2) { title } }`,
	})
	if len(r.Errors) > 0 {
		t.Fatalf("errores: %v", r.Errors)
	}
	data, _ := json.Marshal(r.Data)
	if !strings.Contains(string(data), "Cien años de soledad") {
		t.Errorf("esperaba el libro id 2 en %s", data)
	}
}

// TestBookNoEncontrado comprueba que pedir un id inexistente NO da error,
// sino que devuelve el libro como null (vacío). Probar los casos límite
// es lo que distingue a un buen test.
func TestBookNoEncontrado(t *testing.T) {
	schema, _ := NewSchema()
	r := graphql.Do(graphql.Params{
		Schema:        schema,
		RequestString: `{ book(id: 999) { title } }`,
	})
	if len(r.Errors) > 0 {
		t.Fatalf("no esperaba errores, obtuve: %v", r.Errors)
	}

	data := r.Data.(map[string]interface{})
	if data["book"] != nil {
		t.Errorf("esperaba book == null para un id inexistente, obtuve %v", data["book"])
	}
}
