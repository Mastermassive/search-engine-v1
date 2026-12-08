# Engineering Log

This document records design decisions, implementation progress, challenges, and lessons learned along the way.

---

### Week 1

- basic setup and planning
- Created project structure
- Added Document model
- Built an inverted index
- Implemented term to document postings list
- Created a basic keyword search function
- Created a normalise function to standardize terms before indexing
- Implemented lowercasing and basic text normalization
- added a stop words map to filter common words while indexing
- refactored indexing logic into a BuildIndex() function
- Implemented query normalization
- Added support for multi-word queries
- Created an Intersect function for boolean AND queries
- Implemented Boolean AND search using postings list intersections
- created unit tests for normalise, intersect and build index function
- created unit tests for search and multi-search function
- reorganised project structure into logical components and files

### Week 2
- Added support for loading documents from files
- Created a Document structure for indexed files
- Added tests for Document Loader
- Added a stop word filter function
- Built boolean OR search functionality

## Design Decisions
