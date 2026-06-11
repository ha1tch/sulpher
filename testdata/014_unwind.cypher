UNWIND [1, 2, 3] AS x RETURN x
UNWIND $list AS item RETURN item
UNWIND range(1, 10) AS i RETURN i
MATCH (n) WITH collect(n) AS nodes UNWIND nodes AS node RETURN node
