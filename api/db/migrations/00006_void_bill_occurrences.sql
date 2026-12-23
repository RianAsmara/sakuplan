-- +goose Up
-- A reversed payment voids its occurrence, so the due date can be paid again.
ALTER TABLE bill_occurrences ADD COLUMN voided_at timestamptz NULL;

UPDATE bill_occurrences o SET voided_at = reversal.created_at
FROM financial_transactions payment
JOIN financial_transactions reversal ON reversal.id = payment.reversed_by_id
WHERE payment.id = o.transaction_id;

ALTER TABLE bill_occurrences DROP CONSTRAINT bill_occurrences_bill_id_due_date_key;
CREATE UNIQUE INDEX bill_occurrences_paid_uq ON bill_occurrences(bill_id, due_date) WHERE voided_at IS NULL;

-- +goose Down
-- The old schema holds one row per due date. Keep the standing payment, or the
-- last voided one. The payments themselves stay in financial_transactions.
DELETE FROM bill_occurrences o
WHERE o.voided_at IS NOT NULL AND EXISTS (
    SELECT 1 FROM bill_occurrences other
    WHERE other.bill_id = o.bill_id AND other.due_date = o.due_date AND other.id <> o.id
      AND (other.voided_at IS NULL OR (other.voided_at, other.id) > (o.voided_at, o.id))
);
DROP INDEX bill_occurrences_paid_uq;
ALTER TABLE bill_occurrences ADD CONSTRAINT bill_occurrences_bill_id_due_date_key UNIQUE (bill_id, due_date);
ALTER TABLE bill_occurrences DROP COLUMN voided_at;
