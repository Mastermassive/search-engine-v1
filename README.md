# Search Engine

A search engine built from scratch in Go.

## Project Goals

This project aims to implement the core components of a modern search engine without relying on search services like Algolia or Elasticsearch.

Planned features:

- [x] Project setup
- [x] Tokenization
- [x] Inverted Index
- [x] Multi-word Queries
- [ ] TF-IDF Ranking
- [ ] BM25 Ranking
- [ ] Trie-based Autocomplete
- [ ] Fuzzy Search
- [ ] Semantic Search
- [ ] Hybrid Search
- [ ] Search Analytics Dashboard

---

## Tech Stack

### Backend

- Go

### Database (Planned)

- PostgreSQL
- pg_trgm
- pgvector

### Frontend (Planned)

- Next.js
- Tailwind CSS

---

## Architecture Roadmap

```text
Documents
    |
    v
Tokenizer
    |
    v
Inverted Index
    |
    v
Ranking Engine
    |
    v
Search Results
```

---


## Project Structure

```text
search-engine/
├── cmd/
│   └── main.go
│
├── data/
│
├── internal/
│   ├── index/
│   ├── models/
│   └── tokenizer/
│
└── go.mod
```

---

## Future Features

### V1

- Keyword Search
- Inverted Index
- TF-IDF

### V2

- BM25 Ranking
- Autocomplete
- Typo Tolerance

### V3

- Semantic Search
- Hybrid Ranking
- Query Analytics

---

## References

- Stanford CS276 Information Retrieval
- Introduction to Information Retrieval (Manning, Raghavan, Schütze)
- PostgreSQL Full Text Search Documentation
- Elasticsearch Definitive Guide

---

## Author

Dhruv