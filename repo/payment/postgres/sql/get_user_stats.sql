select count(*), coalesce(sum(amount), 0), count(distinct project_id)
from contributions
where user_id = $1;
