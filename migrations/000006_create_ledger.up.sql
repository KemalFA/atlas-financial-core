CREATE TABLE ledger_transactions (
  id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
  transaction_type varchar(100) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE ledger_entries (
  id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
  transaction_id UUID NOT NULL REFERENCES ledger_transactions(id),
  account_id UUID NOT NULL REFERENCES accounts(id),
  entry_type VARCHAR(10) NOT NULL,
  amount BIGINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

  CONSTRAINT amount_positive CHECK (amount > 0)
  CONSTRAINT valid_entry CHECK (entry_type = 'debit' OR entry_type = 'credit') 
);  