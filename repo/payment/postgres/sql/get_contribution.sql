select id, user_id, project_id, amount
from contributions
where id = $1;
