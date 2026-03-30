select count(*), coalesce(sum(amount), 0), count(distinct user_id)
from contributions
where project_id = $1;
