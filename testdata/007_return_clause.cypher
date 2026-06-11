MATCH (n) RETURN n
MATCH (n) RETURN n.name
MATCH (n) RETURN n.name AS name
MATCH (n) RETURN DISTINCT n.name
MATCH (n) RETURN *
MATCH (n) RETURN n.name, n.age
MATCH (n) RETURN n.name AS name, count(*) AS c
