package main

import "C"

/*
#include <stdlib.h>
*/
import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
)

type Dep struct {
	Package string   `json:"package"`
	Version []string `json:"version,omitempty"`
}

type Record struct {
	Fields map[string]string `json:"fields"`
	Deps   [][]Dep           `json:"deps,omitempty"`
}

var DepFields = map[string]struct{}{
	"Depends": {}, "Pre-Depends": {}, "Build-Depends": {}, "Build-Depends-Indep": {},
	"Build-Depends-Arch": {}, "Recommends": {}, "Suggests": {}, "Enhances": {},
	"Conflicts": {}, "Breaks": {}, "Replaces": {}, "Provides": {},
}

func normalizeKey(key string) string {
	return strings.ReplaceAll(strings.ToLower(key), "-", "_")
}

func parseDepField(value string) [][]Dep {
	var groups [][]Dep
	for _, group := range strings.Split(value, ",") {
		group = strings.TrimSpace(group)
		if group == "" {
			continue
		}
		var deps []Dep
		for _, alt := range strings.Split(group, "|") {
			alt = strings.TrimSpace(alt)
			if alt == "" {
				continue
			}
			d := Dep{}
			if idx := strings.Index(alt, "("); idx != -1 {
				d.Package = strings.TrimSpace(alt[:idx])
				d.Version = strings.Fields(strings.TrimSpace(alt[idx+1 : len(alt)-1]))
			} else {
				d.Package = alt
			}
			deps = append(deps, d)
		}
		if len(deps) > 0 {
			groups = append(groups, deps)
		}
	}
	return groups
}

func ParseDeb822File(filename string) ([]Record, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var records []Record
	var current Record
	current.Fields = make(map[string]string)
	var lastKey string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimRight(line, "\r\n")
		if line == "" || strings.HasPrefix(line, "#") {
			if len(current.Fields) > 0 {
				records = append(records, current)
				current = Record{Fields: make(map[string]string)}
			}
			lastKey = ""
			continue
		}

		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if lastKey != "" {
				current.Fields[lastKey] += "\n" + strings.TrimSpace(line)
			}
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		nkey := normalizeKey(key)
		current.Fields[nkey] = val
		lastKey = nkey

		if _, ok := DepFields[key]; ok {
			current.Deps = parseDepField(val)
		}
	}

	if len(current.Fields) > 0 {
		records = append(records, current)
	}

	return records, nil
}

// Экспорт в JSON для Python
func RecordsToJSON(records []Record) string {
	b, _ := json.Marshal(records)
	return string(b)
}

//export ParseDeb822JSON
func ParseDeb822JSON(cFilename *C.char) *C.char {
	filename := C.GoString(cFilename)
	recs, err := ParseDeb822File(filename)
	if err != nil {
		return C.CString("[]")
	}
	return C.CString(RecordsToJSON(recs))
}

func main() {}
