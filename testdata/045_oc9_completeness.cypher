RETURN acos(0.5)
RETURN asin(0.5)
RETURN atan(0.5)
RETURN atan2(0.5, 0.6)
RETURN cot(0.5)
RETURN degrees(3.14159)
RETURN haversin(0.5)
RETURN radians(180)
RETURN isNaN(0.0 / 0.0)
RETURN e()
MATCH ()-[r]->() RETURN startNode(r), endNode(r)
RETURN timestamp()
RETURN randomUUID()
MATCH (n) RETURN valueType(n.x)
RETURN toFloatOrNull('3.14')
RETURN toBooleanOrNull('true')
MATCH (n:Person WHERE n.age > 18) RETURN n
MATCH (n:Person WHERE n.name STARTS WITH 'A')-[:KNOWS]->(m) RETURN n, m
MATCH (n WHERE n.score > 90) RETURN n
