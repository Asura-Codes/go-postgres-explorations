package domain

import "github.com/pgvector/pgvector-go"

// Product is an item of the catalog with its vector.
type Product struct {
	Name       string
	Embedding  pgvector.Vector
	Similarity float64 // set by a search: 1 - cosine distance
}
