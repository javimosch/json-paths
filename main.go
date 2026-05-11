package main
import ("encoding/json";"fmt";"io";"os";"strconv")
func main() {
	data, _ := io.ReadAll(os.Stdin)
	var v any
	if err := json.Unmarshal(data, &v); err != nil { fmt.Fprintln(os.Stderr,"JSON error:",err); os.Exit(1) }
	var paths []string
	walk("", v, &paths)
	fmt.Println("[")
	for i, p := range paths {
		if i > 0 { fmt.Println(",") }
		fmt.Printf("  %q", p)
	}
	fmt.Println("\n]")
}
func walk(prefix string, v any, paths *[]string) {
	switch tv := v.(type) {
	case map[string]any:
		if prefix != "" { *paths = append(*paths, prefix) }
		for k, v2 := range tv {
			p := k; if prefix != "" { p = prefix + "." + k }
			walk(p, v2, paths)
		}
	case []any:
		if prefix != "" { *paths = append(*paths, prefix) }
		for i, v2 := range tv {
			p := prefix + "[" + strconv.Itoa(i) + "]"
			walk(p, v2, paths)
		}
	default:
		*paths = append(*paths, prefix)
	}
}
