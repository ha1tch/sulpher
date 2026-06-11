RETURN 0xFF
RETURN 0o77
RETURN 0x1A + 0x0B
RETURN 'hello' || ' ' || 'world'
MATCH (n) RETURN n.first || ' ' || n.last AS fullName
