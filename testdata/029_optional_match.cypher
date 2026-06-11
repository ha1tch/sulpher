OPTIONAL MATCH (n:Person) RETURN n
MATCH (a) OPTIONAL MATCH (a)-[:KNOWS]->(b) RETURN a, b
MATCH (a:Person) OPTIONAL MATCH (a)-[r:KNOWS]->(b) WHERE b.active = true RETURN a, b, r
