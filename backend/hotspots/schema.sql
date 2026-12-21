CREATE TABLE IF NOT EXISTS snapshots (
    snapshot_date DATE NOT NULL,
    platform VARCHAR(24) CHARACTER SET ascii NOT NULL,
    updated_ms BIGINT NOT NULL,
    sample BOOLEAN NOT NULL,
    PRIMARY KEY (snapshot_date, platform)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS topics (
    snapshot_date DATE NOT NULL,
    platform VARCHAR(24) CHARACTER SET ascii NOT NULL,
    topic_id VARCHAR(128) COLLATE utf8mb4_bin NOT NULL,
    title VARCHAR(300) NOT NULL,
    metric_value VARCHAR(64) NOT NULL,
    position INT NOT NULL,
    rank_change INT NOT NULL,
    PRIMARY KEY (snapshot_date, platform, topic_id),
    UNIQUE KEY snapshot_rank (snapshot_date, platform, position),
    FOREIGN KEY (snapshot_date, platform) REFERENCES snapshots (snapshot_date, platform)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
