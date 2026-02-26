-- Asset Management Platform DDL
-- 7 Table Schema (Entity Storage Design)

CREATE DATABASE IF NOT EXISTS asset_management DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE asset_management;

-- 1. entity — 万物皆 Entity
CREATE TABLE entity (
    id VARCHAR(36) NOT NULL,
    fqn VARCHAR(512) NOT NULL COMMENT '全限定名，如 mysql_prod.db_order.t_order',
    fqn_hash VARCHAR(64) NOT NULL COMMENT 'SHA-256(fqn)，用于唯一索引',
    entity_type VARCHAR(64) NOT NULL COMMENT 'table / album / databaseService / database / pipeline 等',
    name VARCHAR(256) NOT NULL,
    display_name VARCHAR(256) DEFAULT NULL,
    description TEXT,
    json JSON COMMENT '异构元数据：Table 有 columns，Album 有 assets 等',
    owner VARCHAR(256) DEFAULT NULL COMMENT '负责人',
    version DECIMAL(8,2) NOT NULL DEFAULT 0.10 COMMENT '乐观锁版本号，每次 +0.1',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at BIGINT UNSIGNED DEFAULT NULL COMMENT 'NULL=未删除，unix_ms=软删除时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_fqn_hash (fqn_hash),
    KEY idx_entity_type (entity_type),
    KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 2. category — 树形类目
CREATE TABLE category (
    id VARCHAR(36) NOT NULL,
    category_type VARCHAR(32) NOT NULL COMMENT 'asset / business',
    fqn VARCHAR(512) NOT NULL COMMENT '如 asset.数据库.MySQL',
    fqn_hash VARCHAR(64) NOT NULL,
    name VARCHAR(256) NOT NULL,
    display_name VARCHAR(256) DEFAULT NULL,
    description TEXT,
    parent_fqn_hash VARCHAR(64) DEFAULT NULL COMMENT '父节点 fqn_hash，根节点为 NULL',
    json JSON,
    version DECIMAL(8,2) NOT NULL DEFAULT 0.10,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at BIGINT UNSIGNED DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uk_fqn_hash (fqn_hash),
    KEY idx_category_type (category_type),
    KEY idx_parent_fqn_hash (parent_fqn_hash),
    KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 3. category_usage — 类目与资产的关联
CREATE TABLE category_usage (
    id VARCHAR(36) NOT NULL,
    category_fqn_hash VARCHAR(64) NOT NULL,
    entity_fqn_hash VARCHAR(64) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_category_entity (category_fqn_hash, entity_fqn_hash),
    KEY idx_entity_fqn_hash (entity_fqn_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 4. tag — 树形标签
CREATE TABLE tag (
    id VARCHAR(36) NOT NULL,
    fqn VARCHAR(512) NOT NULL COMMENT '如 Classification.Sensitive.PII',
    fqn_hash VARCHAR(64) NOT NULL,
    name VARCHAR(256) NOT NULL,
    display_name VARCHAR(256) DEFAULT NULL,
    description TEXT,
    parent_fqn_hash VARCHAR(64) DEFAULT NULL,
    json JSON,
    version DECIMAL(8,2) NOT NULL DEFAULT 0.10,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at BIGINT UNSIGNED DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uk_fqn_hash (fqn_hash),
    KEY idx_parent_fqn_hash (parent_fqn_hash),
    KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 5. tag_usage — 标签与实体的关联
CREATE TABLE tag_usage (
    id VARCHAR(36) NOT NULL,
    tag_fqn_hash VARCHAR(64) NOT NULL,
    entity_fqn_hash VARCHAR(64) NOT NULL,
    label_type VARCHAR(32) NOT NULL DEFAULT 'Manual' COMMENT 'Manual / Derived / Propagated',
    state VARCHAR(32) NOT NULL DEFAULT 'Confirmed' COMMENT 'Suggested / Confirmed',
    source VARCHAR(64) DEFAULT NULL COMMENT '来源（connector 名等）',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_tag_entity (tag_fqn_hash, entity_fqn_hash),
    KEY idx_entity_fqn_hash (entity_fqn_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 6. entity_relationship — 通用关系表
CREATE TABLE entity_relationship (
    id VARCHAR(36) NOT NULL,
    from_id VARCHAR(36) NOT NULL,
    from_entity_type VARCHAR(64) NOT NULL,
    to_id VARCHAR(36) NOT NULL,
    to_entity_type VARCHAR(64) NOT NULL,
    relation VARCHAR(64) NOT NULL COMMENT 'OWNS / MANAGES / UPSTREAM / HAS_DOMAIN / HAS_PROCESS',
    json JSON COMMENT '关系附加信息',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_from_to_relation (from_id, to_id, relation),
    KEY idx_from_id (from_id),
    KEY idx_to_id (to_id),
    KEY idx_relation (relation)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
