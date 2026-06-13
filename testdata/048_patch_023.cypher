MATCH (n) WHERE EXISTS { (n)-[:KNOWS]->(m) } RETURN n
MATCH (n) WHERE EXISTS { MATCH (n)-[:KNOWS]->(m) } RETURN n
MATCH (a)-[*2..5]->(b) RETURN a, b
MATCH (a)-[*3]->(b) RETURN a, b
