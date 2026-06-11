# API GraphQL — Biblioteca (Go)

[![CI](https://github.com/samuelcatalanz123/graphql-api-go/actions/workflows/ci.yml/badge.svg)](https://github.com/samuelcatalanz123/graphql-api-go/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-green)

Una API **GraphQL** de una biblioteca de libros, hecha en **Go**. A diferencia de
una API REST, el cliente pide **exactamente los campos que necesita** desde una
sola dirección (`/graphql`). Incluye un **playground** interactivo en el navegador.

## Uso

```bash
go run .
```

Abre **http://localhost:8080/graphql** en el navegador para usar el *playground*
(GraphiQL). Escribe una consulta y pulsa ▶️:

```graphql
{
  books { title author year }
}

{
  book(id: 1) { title }
}
```

También puedes consultar con `curl`:

```bash
curl -X POST -H "Content-Type: application/json" \
  -d '{"query":"{ books { title author } }"}' http://localhost:8080/graphql
```

## Qué se puede consultar

- `books` → todos los libros.
- `book(id: Int!)` → un libro por su id.
- Campos: `id`, `title`, `author`, `year`.

## Cómo funciona

- `internal/api/schema.go` define el **esquema GraphQL**: el tipo `Book`, los datos
  (en memoria) y las consultas (`books`, `book`) con sus *resolvers* (las funciones
  que devuelven los datos).
- `main.go` sirve el esquema con un handler que además ofrece el *playground*.

## Estructura

```
main.go                 servidor + playground (/graphql)
internal/api/           esquema GraphQL (tipos, queries, resolvers) + prueba
```

## Pruebas

```bash
go test ./...
```

La prueba ejecuta consultas GraphQL y comprueba que devuelven los datos correctos
(sin necesitar un servidor HTTP).

## Stack

Go (net/http) · GraphQL (github.com/graphql-go/graphql + graphql-go/handler).
