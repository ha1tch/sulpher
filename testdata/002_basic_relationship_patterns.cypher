MATCH (a)--(b) RETURN a, b
MATCH (a)-[:KNOWS]->(b) RETURN a, b
MATCH (a)<-[:KNOWS]-(b) RETURN a, b
MATCH (a)-[r]->(b) RETURN a, r, b
MATCH (a)-[r:KNOWS]->(b) RETURN a, r, b
MATCH (a)-[:KNOWS|LIKES]->(b) RETURN a, b
