MATCH (n) WHERE ALL(x IN n.scores WHERE x > 5) RETURN n
MATCH (n) WHERE ANY(x IN n.scores WHERE x > 5) RETURN n
MATCH (n) WHERE NONE(x IN n.scores WHERE x < 0) RETURN n
MATCH (n) WHERE SINGLE(x IN n.scores WHERE x > 90) RETURN n
