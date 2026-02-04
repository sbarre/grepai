package main

import (
	"encoding/gob"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"time"
)

// Symbol represents a code symbol (function, method, class, etc.)
type Symbol struct {
	Name      string
	Kind      string
	File      string
	Line      int
	EndLine   int
	Signature string
	Receiver  string
	Exported  bool
	Language  string
}

// Reference represents a reference/call to a symbol
type Reference struct {
	SymbolName string
	File       string
	Line       int
	Column     int
	Context    string
	CallerName string
	CallerFile string
	CallerLine int
}

// CallEdge represents a caller->callee relationship
type CallEdge struct {
	Caller   string
	Callee   string
	File     string
	Line     int
	CallType string
}

// SymbolIndex is the main index structure
type SymbolIndex struct {
	Symbols    map[string][]Symbol
	References map[string][]Reference
	CallGraph  []CallEdge
	Version    int
	UpdatedAt  time.Time
}

type gobSymbolData struct {
	Index     SymbolIndex
	FileIndex map[string]bool
}

func main() {
	jsonOutput := flag.Bool("json", false, "Output as JSON")
	showRefs := flag.Bool("refs", false, "Show references too")
	filterLang := flag.String("lang", "", "Filter by language (e.g., ruby)")
	flag.Parse()

	path := ".grepai/symbols.gob"
	if flag.NArg() > 0 {
		path = flag.Arg(0)
	}

	file, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", path, err)
		os.Exit(1)
	}
	defer file.Close()

	var data gobSymbolData
	if err := gob.NewDecoder(file).Decode(&data); err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding: %v\n", err)
		os.Exit(1)
	}

	if *jsonOutput {
		outputJSON(data, *filterLang, *showRefs)
	} else {
		outputText(data, *filterLang, *showRefs)
	}
}

func outputJSON(data gobSymbolData, filterLang string, showRefs bool) {
	output := struct {
		Stats struct {
			TotalSymbols    int       `json:"total_symbols"`
			TotalReferences int       `json:"total_references"`
			TotalFiles      int       `json:"total_files"`
			TotalEdges      int       `json:"total_edges"`
			UpdatedAt       time.Time `json:"updated_at"`
		} `json:"stats"`
		Symbols    map[string][]Symbol    `json:"symbols,omitempty"`
		References map[string][]Reference `json:"references,omitempty"`
	}{}

	totalSyms := 0
	totalRefs := 0
	filteredSymbols := make(map[string][]Symbol)

	for name, syms := range data.Index.Symbols {
		var filtered []Symbol
		for _, s := range syms {
			if filterLang == "" || s.Language == filterLang {
				filtered = append(filtered, s)
			}
		}
		if len(filtered) > 0 {
			filteredSymbols[name] = filtered
			totalSyms += len(filtered)
		}
	}

	for _, refs := range data.Index.References {
		totalRefs += len(refs)
	}

	output.Stats.TotalSymbols = totalSyms
	output.Stats.TotalReferences = totalRefs
	output.Stats.TotalFiles = len(data.FileIndex)
	output.Stats.TotalEdges = len(data.Index.CallGraph)
	output.Stats.UpdatedAt = data.Index.UpdatedAt
	output.Symbols = filteredSymbols

	if showRefs {
		output.References = data.Index.References
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(output)
}

func outputText(data gobSymbolData, filterLang string, showRefs bool) {
	// Count stats
	totalSyms := 0
	langCount := make(map[string]int)
	kindCount := make(map[string]int)

	for _, syms := range data.Index.Symbols {
		for _, s := range syms {
			if filterLang == "" || s.Language == filterLang {
				totalSyms++
				langCount[s.Language]++
				kindCount[s.Kind]++
			}
		}
	}

	totalRefs := 0
	for _, refs := range data.Index.References {
		totalRefs += len(refs)
	}

	fmt.Printf("=== Symbol Index Stats ===\n")
	fmt.Printf("Updated: %s\n", data.Index.UpdatedAt.Format(time.RFC3339))
	fmt.Printf("Files indexed: %d\n", len(data.FileIndex))
	fmt.Printf("Total symbols: %d\n", totalSyms)
	fmt.Printf("Total references: %d\n", totalRefs)
	fmt.Printf("Call graph edges: %d\n\n", len(data.Index.CallGraph))

	fmt.Printf("=== By Language ===\n")
	langs := make([]string, 0, len(langCount))
	for l := range langCount {
		langs = append(langs, l)
	}
	sort.Strings(langs)
	for _, l := range langs {
		fmt.Printf("  %s: %d\n", l, langCount[l])
	}

	fmt.Printf("\n=== By Kind ===\n")
	kinds := make([]string, 0, len(kindCount))
	for k := range kindCount {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	for _, k := range kinds {
		fmt.Printf("  %s: %d\n", k, kindCount[k])
	}

	fmt.Printf("\n=== Symbols ===\n")
	names := make([]string, 0, len(data.Index.Symbols))
	for name := range data.Index.Symbols {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		syms := data.Index.Symbols[name]
		for _, s := range syms {
			if filterLang == "" || s.Language == filterLang {
				fmt.Printf("  %s [%s] %s:%d (%s)\n", s.Name, s.Kind, s.File, s.Line, s.Language)
			}
		}
	}

	if showRefs {
		fmt.Printf("\n=== References ===\n")
		refNames := make([]string, 0, len(data.Index.References))
		for name := range data.Index.References {
			refNames = append(refNames, name)
		}
		sort.Strings(refNames)

		for _, name := range refNames {
			refs := data.Index.References[name]
			fmt.Printf("  %s (%d refs)\n", name, len(refs))
			for _, r := range refs {
				fmt.Printf("    <- %s @ %s:%d\n", r.CallerName, r.File, r.Line)
			}
		}
	}
}
