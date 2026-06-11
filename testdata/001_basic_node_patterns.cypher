MATCH (n) RETURN n
MATCH (n:Person) RETURN n
MATCH (n:Person:Employee) RETURN n
MATCH (n {name: 'Alice'}) RETURN n
MATCH (n:Person {name: 'Alice', age: 30}) RETURN n
