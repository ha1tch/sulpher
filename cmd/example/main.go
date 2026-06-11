// Command example demonstrates sulpher's public API.
package main

import (
	"fmt"
	"os"

	"github.com/ha1tch/sulpher"
	"github.com/ha1tch/sulpher/pkg/version"
)

func main() {
	fmt.Println(version.Full())
	fmt.Println()

	queries := []string{
		`MATCH (n:Person)-[:KNOWS]->(m:Person) RETURN n.name, m.name`,
		`MATCH (n) WHERE n.age > 30 RETURN n.name ORDER BY n.name ASC LIMIT 10`,
		`CREATE (n:Person {name: 'Alice', age: 30})`,
		`MERGE (n:Person {name: $name}) ON CREATE SET n.created = timestamp() ON MATCH SET n.updated = timestamp()`,
		`MATCH (n:Person) WITH n, count(*) AS c WHERE c > 1 RETURN n.name, c`,
		`MATCH (a)-[r*1..3]->(b) WHERE a.name = 'Alice' RETURN b`,
		`MATCH p = shortestPath((a:Person)-[:KNOWS*]-(b:Person)) WHERE a.name = 'Alice' AND b.name = 'Bob' RETURN p`,
	}

	for i, q := range queries {
		fmt.Printf("=== Query %d ===\n%s\n\n", i+1, q)
		ast, errors := sulpher.Parse(q)
		if len(errors) > 0 {
			fmt.Fprintf(os.Stderr, "Parse errors:\n")
			for _, e := range errors {
				fmt.Fprintf(os.Stderr, "  %s\n", e)
			}
			fmt.Println()
			continue
		}

		fmt.Println("Parsed AST:")
		fmt.Println(ast.String())

		insp := sulpher.NewInspector(ast)
		if matches := insp.FindMatchClauses(); len(matches) > 0 {
			fmt.Printf("  MATCH clauses : %d\n", len(matches))
		}
		if returns := insp.FindReturnClauses(); len(returns) > 0 {
			fmt.Printf("  RETURN clauses: %d\n", len(returns))
		}
		if calls := insp.FindFunctionCalls(); len(calls) > 0 {
			fmt.Printf("  Function calls: %d\n", len(calls))
		}
		if params := insp.FindParameters(); len(params) > 0 {
			fmt.Printf("  Parameters    : %d\n", len(params))
		}
		fmt.Println()
	}
}
