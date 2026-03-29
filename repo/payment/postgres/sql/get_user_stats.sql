select count(*), coalesce(sum(amount), 0)
from contributions
where user_id = $1;
