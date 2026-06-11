MATCH (n:Temp) DELETE n FINISH
CREATE (:Log {msg: 'done'}) FINISH
