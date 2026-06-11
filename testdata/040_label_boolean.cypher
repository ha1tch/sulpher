MATCH (n:Person&Employee) RETURN n
MATCH (n:Person|Bot) RETURN n
MATCH (n:!Deleted) RETURN n
MATCH (n:(Person|Employee)&!Bot) RETURN n
MATCH (n:%) RETURN n
MATCH (a:Person)-[:KNOWS|LIKES]->(b:Person|Bot) RETURN a, b
