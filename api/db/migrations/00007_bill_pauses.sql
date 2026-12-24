-- +goose Up
-- The time a bill was stopped. Due dates strictly between the two days are not
-- owed after the bill is started again; earlier unpaid ones still are.
CREATE TABLE bill_pauses (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    bill_id uuid NOT NULL REFERENCES recurring_bills(id),
    user_id uuid NOT NULL REFERENCES users(id),
    -- Calendar days of the user. resumed_on is NULL while the bill is stopped.
    stopped_on date NOT NULL,
    resumed_on date NULL
);
CREATE INDEX bill_pauses_bill_idx ON bill_pauses(bill_id);
CREATE UNIQUE INDEX bill_pauses_open_uq ON bill_pauses(bill_id) WHERE resumed_on IS NULL;

-- Contributions were described in English in the user's own history.
UPDATE financial_transactions t SET note='Menabung untuk ' || g.name
FROM saving_goal_contributions c JOIN saving_goals g ON g.id=c.goal_id
WHERE c.transaction_id=t.id AND t.note='saving goal contribution';

-- +goose Down
UPDATE financial_transactions t SET note='saving goal contribution'
FROM saving_goal_contributions c
WHERE c.transaction_id=t.id;
DROP TABLE bill_pauses;
