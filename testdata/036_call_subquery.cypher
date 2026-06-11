MATCH (t:Team) CALL (t) { MATCH (p:Player)-[:PLAYS_FOR]->(t) RETURN count(p) AS members } RETURN t.name, members
CALL { MATCH (n:Person) RETURN n LIMIT 10 }
MATCH (a) CALL (a) { MATCH (a)-[:KNOWS]->(b) RETURN b } RETURN a, b
CALL (n) { WITH n MATCH (n)-[:LIKES]->(m) RETURN m } RETURN n, m
