MATCH p=(a)-[:KNOWS*]->(b) RETURN reduce(total = 0, n IN nodes(p) | total + n.age) AS ageSum
RETURN reduce(acc = '', x IN ['a','b','c'] | acc + x) AS joined
MATCH (n) WITH collect(n.score) AS scores RETURN reduce(s = 0, x IN scores | s + x) AS total
