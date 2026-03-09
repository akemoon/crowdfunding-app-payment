select
    coalesce(sum(amount), 0) as total_contributed_amount,
    count(*) as contributions_num,
    count(distinct project_id) as contributed_projects_num
from contributions
where user_id = $1;
