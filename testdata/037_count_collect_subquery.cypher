MATCH (n:Person) WHERE COUNT { (n)-[:KNOWS]->(m) } > 3 RETURN n
MATCH (n) RETURN n.name, COUNT { (n)-[:LIKES]->() } AS likes
MATCH (p:Person) SET p.friends = COLLECT { MATCH (p)-[:KNOWS]->(f) RETURN f.name }
MATCH (n) RETURN COLLECT { MATCH (n)-[:TAGGED]->(t:Tag) RETURN t.name } AS tags
