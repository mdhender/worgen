# worgen

`worgen` is a Go package for generating large, exported data structures for use in game engines and simulation tools.

The generators are based on Jon F. Zeigler's *Architect of Worlds*. To understand the design process behind the generator, visit Ad Astra Games and buy a copy of the book: `Architect-of-Worlds-v1.06-Greyscale-Export-Parameters-2026-01-06.pdf`.

This repository intentionally keeps documentation sparse. The book's license permits creating a generator, but not republishing the book's content here. Documentation in this project describes how to call the generator; it does not explain the meaning, source context, or design rationale for generation knobs.

## Install

```sh
go get github.com/mdhender/worgen
```

## Example

```go
package main

import "github.com/mdhender/worgen"

func main() {
    generator := worgen.NewGenerator(worgen.Options{Seed1: 1, Seed2: 2})
    output := generator.Generate(worgen.Input{})
    _ = output
}
```

## License

`worgen` is licensed under the GNU Affero General Public License version 3. See [COPYING](COPYING).
