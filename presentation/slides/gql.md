<h2>
    <span class="title-accent">//</span>
    Welcome
</h2>

to GraphQL for Dummies

<div class="version">
Version 0.0.0-preAlpha1
</div>

---

## GraphQL: Beyond REST

**A query language for your API**

- Practical
- Demo-driven
- Opinionated

---

## Subjects

- What is GraphQL?
- GraphQL vs REST
- Types & Schema
- Queries & Mutations
- Multiple resolvers in one request
- Pagination
- Sub-resolvers (nested resolvers)
- Federation
- Tooling

---

## What is GraphQL?

A **query language** for APIs and a **runtime** for executing those queries.

- Developed by Facebook (Meta) in 2012
- Open-sourced in 2015
- Language-agnostic

> "Ask for what you need, get exactly that."

---

## The Problem GraphQL Solves

With REST you often get...

**Over-fetching**: getting more data than you need

```json
GET /movies/123
{
  "id": "...", "title": "Inception", "synopsis": "...",
  "releaseDate": "...", "director": "...", "rating": "PG13",
  "budget": "...", "boxOffice": "...", "awards": [...]
}
```

You just wanted the title.

---

## The Problem GraphQL Solves

...or **Under-fetching**: not getting enough in one request

```
GET /movies/123          → get movie
GET /movies/123/reviews  → get reviews
GET /users/456           → get reviewer profile
GET /users/456/avatar    → get avatar
```

4 round-trips for one screen.

---

## GraphQL vs REST

|                 | REST                       | GraphQL           |
| --------------- | -------------------------- | ----------------- |
| Endpoint        | Many (`/movies`, `/users`) | One (`/graphql`)  |
| Data shape      | Fixed by server            | Defined by client |
| Over-fetching   | Common                     | Eliminated        |
| Under-fetching  | Common                     | Eliminated        |
| Versioning      | `/v1/`, `/v2/`             | Evolve schema     |
| Discoverability | OpenAPI/Swagger            | Introspection     |

---

## The Schema: Your Contract

GraphQL is **strongly typed**. The schema is the contract between client and server.

```graphql
type Movie {
  id: UUID!
  title: String!
  synopsis: String
  releaseDate: Time!
  director: String!
  rating: MovieRating!
}
```

`!` means non-null. No surprises.

---

## Scalar Types

Built-in primitives:

```graphql
String    # UTF-8 text
Int       # 32-bit signed integer
Float     # Double-precision float
Boolean   # true / false
ID        # Unique identifier (serialized as String)
```

Custom scalars for domain types:

```graphql
scalar Time
scalar UUID
```

---

## Enum Types

```graphql
enum MovieRating {
  UNRATED
  G
  PG
  PG13
  R
  NC17
}
```

- Self-documenting
- Validated at the schema level
- No more magic strings

---

## Object Types & Nullability

```graphql
type Movie {
  id: UUID! # never null
  title: String! # never null
  synopsis: String # nullable — not every movie has one
  rating: MovieRating!
}
```

Null safety is **baked into the type system**.

---

## Introspection

GraphQL schemas are **self-documenting**.

```graphql
query {
  __schema {
    types {
      name
      fields {
        name
        type {
          name
        }
      }
    }
  }
}
```

Tools like GraphiQL and Apollo Studio use this to provide **live documentation** and **autocomplete**.

---

## Queries: Ask for What You Need

```graphql
query {
  movie(id: "31de8716-87ca-4acc-a89b-39112c1b6fa8") {
    title
    director
    rating
  }
}
```

Response:

```json
{
  "data": {
    "movie": {
      "title": "The Shawshank Redemption",
      "director": "Frank Darabont",
      "rating": "R"
    }
  }
}
```

---

## Queries: Only What You Asked For

Request more fields → get more fields.
Request fewer → get fewer.

```graphql
query {
  movie(id: "31de8716-87ca-4acc-a89b-39112c1b6fa8") {
    title
  }
}
```

```json
{
  "data": {
    "movie": { "title": "The Shawshank Redemption" }
  }
}
```

The **client** controls the response shape.

---

## Query Arguments & Filters

```graphql
input MoviesFilter {
  title: String
  director: String
  rating: MovieRating
}

type MoviesQuery {
  movies(filter: MoviesFilter): MovieConnection!
}
```

Usage:

```graphql
query {
  movies(filter: { rating: R }) {
    edges {
      node {
        title
        director
      }
    }
  }
}
```

---

## Multiple Resolvers in One Request

This is one of GraphQL's killer features.

```graphql
query {
  movie(id: "31de8716-87ca-4acc-a89b-39112c1b6fa8") {
    title
    rating
  }
  movies(filter: { director: "Christopher Nolan" }) {
    totalCount
    edges {
      node {
        title
        releaseDate
      }
    }
  }
}
```

**One HTTP request. Two independent resolvers. Zero waterfalls.**

---

## Multiple Resolvers: The Response

```json
{
  "data": {
    "movie": {
      "title": "The Shawshank Redemption",
      "rating": "R"
    },
    "movies": {
      "totalCount": 5,
      "edges": [
        { "node": { "title": "Inception", "releaseDate": "2010-07-16" } },
        { "node": { "title": "Interstellar", "releaseDate": "2014-11-07" } }
      ]
    }
  }
}
```

Both results in one payload.

---

## Anti Patterns

<img src="https://i.imgflip.com/b86ctr.jpg" height="500" />

---

## gRESTql

This is REST cosplaying as GraphQL

```graphql
type MoviesQuery {
  getMovie(id: Sring!): Movie
  getMovies(filter: MoviesFilter): [Movie!]!
  getMovieActors(movieId: String!): [Actor!]!
}

type Movie {
  id: String!
  title: String!
}

type Actor {
  id: String!
  name: String!
}
```

---

## gRESTql Problems

- getX: Queries are always "get", name them after the resource they return
- getMovieActors: Must be called once per movie

---

## Now you're playing with power

Do this instead

```graphql
type MoviesQuery {
  movie(id: Sring!): Movie
  movies(filter: MoviesFilter): [Movie!]!
}

type Movie {
  id: String!
  title: String!
  actors: [Actor!]!

  # Could be made paginated / searchable too
  # actors(<pagination/filtering): [Actor!]!
}

type Actor {
  id: String!
  name: String!
}
```

---

## Benefits

- `actors` can be queried for both `movie` and `movies`
- Lazy loaded, no performance cost if not requested
- One query gives you both movies and their actors.

---

## Mutations: Changing Data

Mutations follow the same pattern as queries — but **modify** data.

```graphql
mutation {
  createMovie(
    input: {
      title: "Oppenheimer"
      director: "Christopher Nolan"
      releaseDate: "2023-07-21T00:00:00Z"
      rating: R
    }
  ) {
    id
    title
  }
}
```

You still choose which fields come back.

---

## Mutations: Multiple in One Request

```graphql
mutation {
  addOppenheimer: createMovie(
    input: {
      title: "Oppenheimer"
      director: "Christopher Nolan"
      releaseDate: "2023-07-21"
      rating: R
    }
  ) {
    id
  }

  addBarbie: createMovie(
    input: {
      title: "Barbie"
      director: "Greta Gerwig"
      releaseDate: "2023-07-21"
      rating: PG13
    }
  ) {
    id
  }
}
```

**Aliases** let you call the same mutation twice.

---

## Fragments: Reusable Field Sets

```graphql
fragment MovieSummary on Movie {
  id
  title
  rating
}

query {
  featured: movie(id: "31de8716-...") {
    ...MovieSummary
    synopsis
  }
  latest: movie(id: "e9b7a8c0-...") {
    ...MovieSummary
  }
}
```

DRY — don't repeat your field selections.

---

## Variables: Parameterized Queries

Don't interpolate values into query strings.

```graphql
query GetMovie($id: UUID!) {
  movie(id: $id) {
    title
    director
    rating
  }
}
```

Variables passed separately:

```json
{ "id": "31de8716-87ca-4acc-a89b-39112c1b6fa8" }
```

Safe, cacheable, reusable.

---

## Errors in GQL

<img src="https://i.redd.it/ru6pzmui4yrg1.jpeg" height="500" />

Don't worry, there's method to this madness

---

## Error Handling

GraphQL errors are **partial** — you can return data _and_ errors.

```json
{
  "data": {
    "movie": null,
    "movies": { "edges": [...] }
  },
  "errors": [
    {
      "message": "movie not found for: {ID:bad-uuid}",
      "path": ["movie"]
    }
  ]
}
```

The rest of the response is still usable.

---

## Pagination: Cursor-based

```graphql
type MovieConnection {
  edges: [MovieEdge!]!
  pageInfo: PageInfo!
  totalCount: Int!
}

type MovieEdge {
  cursor: String!
  node: Movie!
}

type PageInfo {
  startCursor: String
  endCursor: String
  hasNextPage: Boolean!
  hasPreviousPage: Boolean!
}
```

This is the **Relay Cursor Connection** spec — the industry standard.

---

## Pagination: Querying Pages

```graphql
query {
  movies(first: 10, after: "cursor_from_last_page") {
    totalCount
    pageInfo {
      hasNextPage
      endCursor
    }
    edges {
      cursor
      node {
        title
        rating
      }
    }
  }
}
```

---

## Pagination: Examples

Let's take a resolver that returns 20 items, and we have cursor `bG9s` that is the element at index `i=9`.

| First | Last | After | Before | Result         |
| ----- | ---- | ----- | ------ | -------------- |
| 5     | -    | -     | -      | Items 0 to 4   |
| 15    | -    | -     | -      | Items 0 to 14  |
| 5     | -    | bG9s  | -      | Items 10 to 14 |
| 15    | -    | bG9s  | -      | Items 10 to 19 |
| 5     | -    | -     | bG9s   | Items 0 to 4   |
| 15    | -    | -     | bG9s   | Items 0 to 8   |

---

## Pagination: Examples (cont.)

Let's take a resolver that returns 20 items, and we have cursor `bG9s` that is the element at index `i=9`.

| First | Last | After | Before | Result       |
| ----- | ---- | ----- | ------ | ------------ |
| -     | 5    | -     | -      | [INVALID]    |
| -     | 15   | -     | -      | [INVALID]    |
| -     | 5    | bG9s  | -      | [INVALID]    |
| -     | 15   | bG9s  | -      | [INVALID]    |
| -     | 5    | -     | bG9s   | Items 4 to 8 |
| -     | 15   | -     | bG9s   | Items 0 to 8 |

---

## Sub-Resolvers (Nested Resolvers)

Each field on a type can have its own resolver.

```graphql
type Movie {
  id: UUID!
  title: String!
  director: String! # resolved from movies-api
  reviews: [Review!]! # resolved by reviews-api
}
```

The client just asks for fields — the server figures out where to get them.

---

## Sub-Resolvers: How It Works

```
Query: { movie { title reviews { score } } }
          │              │
          ▼              ▼
    MovieResolver   ReviewResolver
    (movies-api)    (reviews-api)
          │              │
          └──────┬────────┘
                 ▼
            merged result
```

Resolvers are composable. Each one only knows about its own data.

---

## Federation: GraphQL at Scale

One schema. Many services.

```
┌─────────────────────────────────────────┐
│             GraphQL Gateway             │
│             (Apollo Router)             │
└──────┬────────────────┬─────────────────┘
       │                │
       ▼                ▼
  movies-api       reviews-api
  (Movie type)     (Review type)
```

Each service owns its part of the graph.

---

## Federation: The `@key` Directive

```graphql
# movies-api
type Movie @key(fields: "id") {
  id: UUID!
  title: String!
  director: String!
  rating: MovieRating!
}
```

The `@key` makes `Movie` an **entity** — other services can extend it.

---

## Federation: Extending Entities

```graphql
# reviews-api
type Movie @key(fields: "id") {
  id: UUID! # reference only
  reviews: [Review!]!
}

type Review {
  id: UUID!
  score: Int!
  body: String!
  author: String!
}
```

reviews-api adds `reviews` to `Movie` without touching movies-api.

---

## Federation: The Query Plan

```graphql
query {
  movie(id: "31de8716-...") {
    title # → movies-api
    rating # → movies-api
    reviews {
      # → reviews-api
      score
      author
    }
  }
}
```

The gateway builds a **query plan**, fetches from each service, and merges the result. Transparent to the client.

---

## Federation: We've gone too far

<img src="https://i.imgflip.com/b0xtcn.jpg" height="500" />

---

## Federation: We've gone too far

```graphql
query {
  movie(id: "31de8716-...") {
    title # → movies-api
    reviews {
      # → reviews-api
      score
      movie {
        # → movies-api
        reviews {
          # → reviews-api
          movie {
            # → movies-api
            reviews {
              # → reviews-api
              score
            }
          }
        }
      }
    }
  }
}
```

---

## Sub-Resolvers: The N+1 Problem

Fetching reviews for a list of movies naively:

```
1 query → get 50 movies
50 queries → get reviews for each movie
```

**51 database queries** for one GraphQL request. 😱

Solution: **DataLoader** — batch and cache child resolver calls.

---

## DataLoader Pattern

```
movies resolver → [id1, id2, id3, ...]
                        ↓
                   DataLoader
                        ↓
             SELECT * FROM reviews
             WHERE movie_id IN (id1, id2, id3)
                        ↓
              1 query, batched result ✓
```

One query regardless of how many movies.

---

## Federation: Benefits

- **Independent deployments** — each service ships on its own
- **Team ownership** — teams own their slice of the graph
- **Single client API** — one endpoint, one schema
- **Incremental adoption** — migrate service by service

---

## Tooling

| Tool                   | Purpose                                 |
| ---------------------- | --------------------------------------- |
| **GraphiQL**           | In-browser IDE, ships with most servers |
| **Apollo Studio**      | Schema registry, metrics, explorer      |
| **Apollo Router**      | Federation gateway                      |
| **gqlgen** (Go)        | Schema-first code generation            |
| **graphql-codegen**    | Client types from schema                |
| **Insomnia / Postman** | API testing                             |

---

## gqlgen: Schema-First in Go

Define your schema → generate your interfaces.

```go
type MoviesQueryResolver interface {
    Movie(ctx context.Context, id uuid.UUID) (*model.Movie, error)
    Movies(ctx context.Context) (*model.MovieConnection, error)
}
```

Implement the interface, wire it up — done.

---

## Real Example: movies-api

```go
func (r *moviesQueryResolver) Movie(
    ctx context.Context,
    id uuid.UUID,
) (*model.Movie, error) {
    movie, err := r.MoviesService.GetMovie(ctx, id)
    if movie == nil {
        return nil, fmt.Errorf("movie not found for: {ID:%s}", id)
    }
    return &model.Movie{
        ID:       movie.ID,
        Title:    movie.Title,
        Director: movie.Director,
        Rating:   movie.Rating,
    }, nil
}
```

---

## When to Use GraphQL

**Good fit:**

- Multiple clients with different data needs (web, mobile, TV)
- Aggregating data from multiple services
- Rapidly evolving APIs
- Teams working on the same API surface

**Not the best fit:**

- Simple CRUD with one client
- File uploads (use REST + pre-signed URLs)
- Real-time streams (consider gRPC/WebSockets)

---

## Takeaways

- GraphQL lets **clients** define the shape of the response
- One request can fetch from **multiple resolvers**
- Sub-resolvers compose — each field knows its own data source
- Federation scales GraphQL across **multiple teams and services**
- The schema is the **contract** — strongly typed, self-documented

---

## Questions?

```graphql
query {
  answers(filter: { confusion: HIGH }) {
    edges {
      node {
        question
        answer
      }
    }
  }
}
```
