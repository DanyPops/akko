// export_test.go — white-box test exports (compiled only during `go test`).
package weather

// ExportBuildOutput lets tests call buildOutput directly.
func ExportBuildOutput(r Reading) waybarOut { return buildOutput(r) }

// ExportStaleOutput lets tests call staleOutput directly.
func ExportStaleOutput(r Reading) waybarOut { return staleOutput(r) }

// ExportParse lets tests call parse with known JSON without HTTP.
func ExportParse(data []byte) Reading {
	r, _ := parse(data)
	return r
}

// ExportParseErr lets tests assert error behaviour of parse.
func ExportParseErr(data []byte) (Reading, error) { return parse(data) }

// ExportWeatherCondition exposes the code → condition mapping.
func ExportWeatherCondition(code int) condition { return weatherCondition(code) }

// ExportWindArrow exposes the direction → arrow mapping.
func ExportWindArrow(dir string) string { return windArrow(dir) }
