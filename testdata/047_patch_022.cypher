MATCH (a)-[*]->(b) RETURN a, b
MATCH (a)-[*3]->(b) RETURN a, b
MATCH (a)-[*3..]->(b) RETURN a, b
MATCH (a)-[*3..5]->(b) RETURN a, b
MATCH (a)-[*..5]->(b) RETURN a, b
MATCH p = shortestPath((a:Person)-[*]-(b:Person)) RETURN p
MATCH p = allShortestPaths((a:Person)-[*]-(b:Person)) RETURN p
MATCH p = allShortestPaths((a)-[:KNOWS*]-(b)) RETURN length(p)
