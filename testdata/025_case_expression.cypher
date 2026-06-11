RETURN CASE 1 WHEN 1 THEN 'one' ELSE 'other' END
RETURN CASE WHEN n.age < 18 THEN 'minor' WHEN n.age < 65 THEN 'adult' ELSE 'senior' END
MATCH (n) RETURN CASE n.status WHEN 'active' THEN 1 WHEN 'inactive' THEN 0 ELSE -1 END
MATCH (n) RETURN CASE WHEN n.score > 90 THEN 'A' WHEN n.score > 80 THEN 'B' ELSE 'C' END AS grade
