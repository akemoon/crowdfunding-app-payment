select
    coalesce(sum(amount), 0) as current_amount,
    count(*) as contributions_num,
    count(distinct user_id) as contributers_num
from contributions
where project_id = $1;
