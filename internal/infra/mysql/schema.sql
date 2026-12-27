-- CREATE DATABASE IF NOT EXISTS shorty
--     CHARACTER SET utf8mb4
--     COLLATE utf8mb4_0900_ai_ci;

-- USE shorty

CREATE TABLE IF NOT EXISTS account (
  account_id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '계정 ID',
  account_uuid BINARY(16) NOT NULL COMMENT '외부 노출용 계정 UUID',
  role VARCHAR(20) NOT NULL COMMENT '계정 role',
  status VARCHAR(20) NOT NULL COMMENT '계정 상태', -- ('ACTIVE', 'INACTIVE', 'SUSPENDED')
  created_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) COMMENT '생성 일시',
  updated_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6) COMMENT '수정 일시',
  deleted_at TIMESTAMP(6) NULL DEFAULT NULL COMMENT '삭제 일시',
  PRIMARY KEY (account_id),
  UNIQUE KEY idx_accountuuid (account_uuid),
  INDEX idx_status_createdat (status, created_at DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='계정 정보';

CREATE TABLE IF NOT EXISTS account_credential (
  account_credential_id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '계정 인증정보 ID',
  account_id BIGINT UNSIGNED NOT NULL COMMENT '계정 ID',
  provider VARCHAR(32) NOT NULL COMMENT '인증 타입', -- LOCAL(application 로그인), INTERNAL(외부 시스템으로 http 요청) 
  identifier VARCHAR(255) NOT NULL COMMENT 'id 고유 식별자(ldap, email 등)',
  password_hash VARCHAR(255) NULL DEFAULT NULL COMMENT '비밀번호 해시(외부 api 를 통한 로그인은 없을수도 있음)',
  created_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) COMMENT '생성 일시',
  updated_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6) COMMENT '수정 일시',
  deleted_at TIMESTAMP(6) NULL DEFAULT NULL COMMENT '삭제 일시',
  PRIMARY KEY (account_credential_id),
  UNIQUE KEY idx_accountid (account_id),
  UNIQUE KEY idx_provider_identifier (provider, identifier)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='계정 인증 정보';

CREATE TABLE IF NOT EXISTS account_history (
  account_history_id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '계정 history ID',
  account_id BIGINT UNSIGNED NOT NULL COMMENT '계정 ID',
  event_type VARCHAR(32) NOT NULL COMMENT '수행 액션',
  description VARCHAR(255) NULL DEFAULT NULL COMMENT '상세 변경 내용 또는 사유',
  ip_address VARCHAR(45) NULL DEFAULT NULL COMMENT '요청 클라이언트 IP (IPv6 대응)',
  user_agent VARCHAR(512) NULL DEFAULT NULL COMMENT '요청 클라이언트 User-Agent',
  created_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) COMMENT '발생 일시',
  PRIMARY KEY (account_history_id),
  INDEX idx_accountid_createdat (account_id, created_at DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='계정 히스토리';