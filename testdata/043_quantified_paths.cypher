MATCH (a)-[:KNOWS]->{2,5}(b) RETURN a, b
MATCH (a)-[]->{1,3}(b) RETURN a, b
MATCH (a:Person)-[:FOLLOWS]->{2}(b:Person) RETURN a, b
