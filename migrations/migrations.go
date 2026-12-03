// Package migrations empaqueta las migraciones SQL versionadas (goose).
// El contenido se incrusta en el binario para que se apliquen al arrancar.
package migrations

import "embed"

// El patrón general permite embeber el SQL de las migraciones. La única
// migración del proyecto es 00001_baseline_schema.sql (D9).
//
//go:embed *
var FS embed.FS
