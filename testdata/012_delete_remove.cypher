MATCH (n) DELETE n
MATCH (n) DETACH DELETE n
MATCH (n)-[r]->(m) DELETE r
MATCH (n) REMOVE n.name
MATCH (n) REMOVE n.name, n.age
MATCH (n:Person:Employee) REMOVE n:Employee
