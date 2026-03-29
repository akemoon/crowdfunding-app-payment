select count(*), coalesce(sum(amount), 0)
from contributions
where project_id = $1;
