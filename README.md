# worgen

`worgen` is a Go package for generating large, exported data structures for use in game engines and simulation tools.

The generators are based on Jon F. Zeigler's *[Architect of Worlds](https://www.adastragames.com/products/p/architect-of-worlds-pdf)* (version 1.06). To understand the design process behind the generator, visit Ad Astra Games and buy a copy of the book: [Architect-of-Worlds](https://www.adastragames.com/products/p/architect-of-worlds-pdf).

This repository intentionally keeps documentation sparse. The book's license permits creating a generator, but not republishing the book's content here. Documentation in this project describes how to call the generator; it does not explain the meaning, source context, or design rationale for generation knobs.

## Install

```sh
go get github.com/mdhender/worgen
```

## Example

```go
package main

import (
	"github.com/mdhender/worgen"
	"github.com/mdhender/worgen/prng"
)

func main() {
	random := prng.NewFromSeed(1, 2)
	system := worgen.NewStarSystem(worgen.StarSystemInput{ComponentCount: 1}, random)
	_ = system
}
```

## CLI

```sh
go run ./cmd/worgen -kind full -seed1 1 -seed2 2 -pretty
```

## Documentation

- [API notes](docs/api.md)
- [Coverage](docs/coverage.md)
- [Known limitations](docs/limitations.md)

## Contributors

- Michael D Henderson: project creator and maintainer.
- OpenAI Codex: implementation and documentation assistance.

## License

`worgen` is licensed under the GNU Affero General Public License version 3. See [COPYING](COPYING).
