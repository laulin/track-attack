// Package normandy embeds the design data verbatim. The game never needs the working tree.
package normandy

import _ "embed"

//go:embed normandie_carte_donnees.json
var Data []byte

//go:embed roads.json
var Roads []byte
