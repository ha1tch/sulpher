MATCH (n) RETURN n.name
MATCH (n) RETURN n.address.city
RETURN n['name']
RETURN n[prop]
RETURN n[$key]
