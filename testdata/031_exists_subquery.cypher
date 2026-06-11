MATCH (n) WHERE EXISTS { (n)-[:KNOWS]->(m) } RETURN n
MATCH (n) WHERE EXISTS { MATCH (n)-[:KNOWS]->(m) WHERE m.active = true } RETURN n
MATCH (n) WHERE NOT EXISTS { (n)-[:BLOCKED]->(m) } RETURN n
