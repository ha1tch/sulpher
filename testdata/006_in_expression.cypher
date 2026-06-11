MATCH (n) WHERE n.name IN ['Alice', 'Bob', 'Carol'] RETURN n
MATCH (n) WHERE n.id IN $ids RETURN n
MATCH (n) WHERE NOT n.status IN ['deleted', 'banned'] RETURN n
