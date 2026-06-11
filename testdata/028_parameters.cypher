MATCH (n) WHERE n.name = $name RETURN n
MATCH (n) WHERE n.id = $id RETURN n
CREATE (n:Person {name: $name, age: $age})
MATCH (n) WHERE n.id IN $ids RETURN n
MERGE (n:Person {name: $name}) ON CREATE SET n += $props
