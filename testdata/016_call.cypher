CALL db.labels()
CALL db.labels() YIELD label
CALL db.labels() YIELD label RETURN label
CALL apoc.util.sleep(100)
CALL dbms.procedures() YIELD name, signature RETURN name ORDER BY name
