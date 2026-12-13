CREATE INDEX IF NOT EXISTS idx_usage_allocations_subject
    ON usage_allocations(subject_type, subject_id);
