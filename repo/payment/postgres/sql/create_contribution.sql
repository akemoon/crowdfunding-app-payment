insert into contributions (
    user_id,
    project_id,
    amount
) values ($1, $2, $3)
returning id;
