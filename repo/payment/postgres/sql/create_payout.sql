-- TODO: PayoutWithEvent signature must be updated to accept userID (uuid.UUID) and pass it as $2.
-- consumer → svc.Payout(userID) → repo.PayoutWithEvent(eventID, projectID, userID) → here.
insert into payouts (
    project_id,
    user_id
) values ($1, $2);
