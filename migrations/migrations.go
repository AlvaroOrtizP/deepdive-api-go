// Package migrations empaqueta las migraciones SQL versionadas (goose).
// El contenido se incrusta en el binario para que se apliquen al arrancar.
package migrations

import "embed"

// El patrón general permite que el paquete compile en Fase 1, cuando todavía
// no hay SQL. La Fase 7 añadirá 00001_baseline_schema.sql y será la única
// migración goose del proyecto (D9).
//
//go:embed *
var FS embed.FS
