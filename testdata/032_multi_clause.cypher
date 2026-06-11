MATCH (n:Person) WITH n ORDER BY n.name RETURN n.name LIMIT 10
MATCH (n:Person)-[:KNOWS]->(m) WITH n, count(m) AS friends WHERE friends > 3 RETURN n.name, friends
MATCH (a:Person) WHERE a.age > 30 WITH a MATCH (a)-[:WORKS_AT]->(c:Company) RETURN a.name, c.name
UNWIND range(1,5) AS i WITH i WHERE i % 2 = 0 RETURN i
