MATCH p = (a)-[:KNOWS]->(b) RETURN p
MATCH p = (a)-[:KNOWS*]->(b) RETURN p
MATCH p = shortestPath((a:Person)-[:KNOWS*]-(b:Person)) RETURN p
MATCH p = allShortestPaths((a:Person)-[:KNOWS*]-(b:Person)) RETURN p
MATCH p = (a)-[*1..3]->(b) RETURN length(p)
