MATCH (a:Person) RETURN [(a)-[r:KNOWS]->(b) | b.name] AS friends
MATCH (n:Movie) RETURN [(n)<-[:ACTED_IN]-(a) WHERE a.born > 1970 | a.name] AS actors
RETURN [(a)-[r]->(b) | type(r)] AS relTypes
