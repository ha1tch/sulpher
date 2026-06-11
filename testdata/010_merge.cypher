MERGE (n:Person {name: 'Alice'})
MERGE (n:Person {name: $name})
MERGE (a)-[:KNOWS]->(b)
MERGE (n:Person {name: 'Alice'}) ON CREATE SET n.created = 1
MERGE (n:Person {name: 'Alice'}) ON MATCH SET n.updated = 1
MERGE (n:Person {name: 'Alice'}) ON CREATE SET n.created = 1 ON MATCH SET n.updated = 1
