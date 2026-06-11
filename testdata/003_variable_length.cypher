MATCH (a)-[*]->(b) RETURN a, b
MATCH (a)-[*2]->(b) RETURN a, b
MATCH (a)-[*2..5]->(b) RETURN a, b
MATCH (a)-[*..5]->(b) RETURN a, b
MATCH (a)-[r:KNOWS*1..3]->(b) RETURN a, b
