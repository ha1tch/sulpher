LOAD CSV FROM 'https://example.com/data.csv' AS row RETURN row
LOAD CSV WITH HEADERS FROM 'file:///data.csv' AS row CREATE (:Person {name: row.name})
LOAD CSV WITH HEADERS FROM $url AS row MERGE (:Item {id: toInteger(row.id)})
