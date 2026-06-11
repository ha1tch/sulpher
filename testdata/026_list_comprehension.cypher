RETURN [x IN [1,2,3] | x * 2]
RETURN [x IN [1,2,3] WHERE x > 1 | x * 2]
RETURN [x IN [1,2,3] WHERE x > 1]
MATCH (n) RETURN [x IN collect(n.name) WHERE x STARTS WITH 'A']
