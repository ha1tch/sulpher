MATCH (n) SET n.name = 'Bob'
MATCH (n) SET n.name = 'Bob', n.age = 25
MATCH (n) SET n.name = $name
MATCH (n:Person) SET n:Employee
