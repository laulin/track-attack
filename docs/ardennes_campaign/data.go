// Package ardennes embeds the original scenario and offline road layer.
package ardennes

import _ "embed"

//go:embed carte_ardennes.json
var Data []byte

//go:embed roads.json
var Roads []byte
