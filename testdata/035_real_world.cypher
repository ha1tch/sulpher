MATCH (user:User {id: $userId})-[:FOLLOWS*1..2]->(other:User)
WHERE NOT (user)-[:FOLLOWS]->(other)
  AND user <> other
WITH other, count(*) AS commonFollowers
ORDER BY commonFollowers DESC
RETURN other.name, commonFollowers
LIMIT 10

MATCH (article:Article)<-[:WROTE]-(author:Person)
WHERE article.published = true
  AND article.date > $since
WITH article, author
ORDER BY article.views DESC
RETURN article.title, author.name, article.views
LIMIT 20

MATCH (a:Person)-[r:KNOWS]->(b:Person)
WHERE a.city = b.city
  AND r.since < 2010
RETURN a.name, b.name, r.since
ORDER BY r.since ASC
