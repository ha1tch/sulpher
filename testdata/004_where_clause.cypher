MATCH (n:Person) WHERE n.age > 18 RETURN n
MATCH (n:Person) WHERE n.age >= 18 AND n.active = true RETURN n
MATCH (n:Person) WHERE n.name = 'Alice' OR n.name = 'Bob' RETURN n
MATCH (n:Person) WHERE NOT n.deleted RETURN n
MATCH (n:Person) WHERE n.age > 18 AND NOT n.deleted RETURN n
MATCH (n) WHERE n.name IS NULL RETURN n
MATCH (n) WHERE n.name IS NOT NULL RETURN n
MATCH (n) WHERE n.score > 5 XOR n.active = true RETURN n
