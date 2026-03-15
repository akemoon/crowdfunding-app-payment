select project_id, created_at
from payouts
where project_id = $1 and user_id = $2;
