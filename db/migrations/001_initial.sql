CREATE TABLE families (
  id                      UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  line_group_id           TEXT        NOT NULL UNIQUE,
  monthly_summary_sent_at TIMESTAMPTZ,
  created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE members (
  id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  family_id      UUID        NOT NULL REFERENCES families(id),
  name           TEXT        NOT NULL,
  last_active_at TIMESTAMPTZ,
  last_trigger   TEXT        CHECK (last_trigger IN ('line_reply', 'screen_on')),
  alert1_sent_at TIMESTAMPTZ,
  alert2_sent_at TIMESTAMPTZ,
  alert_hours    INTEGER     NOT NULL DEFAULT 24,
  tasker_token   TEXT        NOT NULL UNIQUE,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_members_family_id ON members(family_id);

CREATE TABLE logs (
  id         BIGSERIAL   PRIMARY KEY,
  member_id  UUID        NOT NULL REFERENCES members(id),
  event      TEXT        NOT NULL CHECK (event IN ('screen_on', 'screen_off')),
  timestamp  TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_logs_member_id_timestamp ON logs(member_id, timestamp);
