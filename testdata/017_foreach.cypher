FOREACH (n IN [1,2,3] | CREATE (:Number {val: n}))
MATCH p=(a)-[:KNOWS*]->(b) FOREACH (n IN nodes(p) | SET n.visited = true)
