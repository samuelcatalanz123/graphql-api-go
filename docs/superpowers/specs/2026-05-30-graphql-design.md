# Diseño: API GraphQL de una biblioteca (Go)

**Fecha:** 2026-05-30 · **Estado:** Aprobado · **Autor:** Samuel (11º proyecto)

## Objetivo

Una API **GraphQL** de una biblioteca de libros. El cliente pide exactamente los
campos que quiere desde una sola dirección (`/graphql`). Incluye un *playground*
interactivo en el navegador. Objetivo de aprendizaje: **GraphQL** (esquema,
tipos, queries, resolvers).

## Qué se puede consultar

- `books` → lista de todos los libros.
- `book(id: Int)` → un libro por su id.
- Campos de cada libro: `id`, `title`, `author`, `year`.

Ejemplo:
```graphql
{ books { title author year } }
{ book(id: 1) { title } }
```

## Arquitectura

```
graphql-api-go/
  main.go                 arranca el servidor; sirve /graphql + playground (GraphiQL)
  internal/api/
    schema.go             tipo Book, datos en memoria, queries (books, book) y resolvers
    schema_test.go        prueba: una query devuelve los libros correctos
  README.md
```

- **schema.go:**
  - `type Book struct { ID int; Title, Author string; Year int }` + lista en memoria.
  - `bookType` (objeto GraphQL con los 4 campos).
  - `queryType` con dos campos: `books` (lista) y `book(id)` (uno), cada uno con su
    `Resolve` que devuelve los datos.
  - `NewSchema() (graphql.Schema, error)`.
- **main.go:** crea el schema, monta `handler.New{Schema, Pretty:true, GraphiQL:true}`
  en `/graphql` (la opción GraphiQL da el playground del navegador). Puerto `:8080`/`PORT`.

## Pruebas

- **schema_test.go:** ejecuta `{ books { title } }` con `graphql.Do` y comprueba que
  no hay errores y que aparece un título conocido. (No necesita servidor HTTP.)
- `go build/vet/test` limpios.

## Dependencias

- `github.com/graphql-go/graphql` — GraphQL en Go.
- `github.com/graphql-go/handler` — handler HTTP + playground GraphiQL.

## Fuera de alcance (YAGNI)

Base de datos real, mutations (crear/editar/borrar), autenticación, paginación.

## Criterios de éxito

1. `go run .` sirve GraphQL en http://localhost:8080/graphql con playground.
2. `{ books { title author } }` devuelve los libros.
3. `book(id: 1)` devuelve el libro correcto.
4. La prueba del schema pasa.
