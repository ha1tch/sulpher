MATCH (n) WHERE n.name =~ 'Al.*' RETURN n
MATCH (n) WHERE NOT n.name =~ 'Al.*' RETURN n
MATCH (n) WHERE n.name =~ '^[A-Z].*' AND n.age > 18 RETURN n
MATCH (n) WHERE n.age != 5 RETURN n
MATCH (n) WHERE n.status != 'deleted' RETURN n
MATCH (a)-[r]->(b) WHERE type(r) != 'BLOCKED' RETURN a, b
