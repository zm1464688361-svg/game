-- ============================================================
-- 途游 AI 客服与呼叫中心 完整数据库设计
-- 依据：《项目需求步骤清单》31 步、《项目深度分析》、《项目需求文档》
-- 字符集统一 utf8mb4，引擎 InnoDB。
-- 约定：
--   1. 幂等一律用唯一索引挡（不依赖应用层判断）
--   2. 并发一律用 version 乐观锁 + 条件 UPDATE（不加分布式锁）
--   3. audit_log 只追加：应用账号仅授予 INSERT/SELECT 权限
--   4. "新工单生效"型配置（SLA/模板）在建单时快照到 ticket
-- ============================================================
-- 表名中文对照（29 张）
--
-- 【身份域】
--   player            玩家档案
--   identity_link     身份归一关联（账号/手机号/微信/设备 → 玩家）
-- 【会话与消息域】
--   session           会话
--   message           统一消息（全渠道共用）
--   quick_entry       首页快捷入口配置
--   evidence_draft    证据收集草稿
--   attachment        附件
-- 【工单域】
--   ticket            工单主表
--   idempotent_key    幂等键登记表
--   ticket_event      工单事件 outbox 表
--   ticket_type_config 工单类型配置
--   sla_config        SLA 时效配置
--   priority_config   路由优先级规则
--   approval_matrix   审批权限矩阵
-- 【坐席与路由域】
--   agent             坐席
--   skill_group       技能组
--   agent_skill       坐席-技能组关系
-- 【审批域】
--   approval          高风险审批单
-- 【通知域】
--   notify_task       通知任务
--   outbound_task     外呼回访任务
--   call_record       400 通话记录
-- 【审计与核验域】
--   audit_log         审计日志（只追加）
--   sensitive_field_config 高敏字段分级配置
--   verify_log        高敏信息核验记录
-- 【知识库与质检域】
--   kb_version        知识库版本
--   kb_entry          知识库条目
--   qc_task           质检任务
--   stats_daily       看板预聚合
--   sensitive_word    敏感词库
-- ============================================================

-- ------------------------------------------------------------
-- 一、身份域（阶段一~二：注册/登录/身份归一）
-- ------------------------------------------------------------

-- 玩家档案（身份归一的主实体，账号/手机号/微信/设备都挂在档案下）
CREATE TABLE player (
    id            BIGINT       NOT NULL AUTO_INCREMENT COMMENT '玩家档案ID',
    primary_mobile VARCHAR(20) NULL COMMENT '主手机号（锚点，一号可绑多账号）',
    nickname      VARCHAR(64)  NULL COMMENT '玩家昵称',
    player_level  VARCHAR(20)  NOT NULL DEFAULT 'normal' COMMENT 'normal|vip|svip（玩家价值加成用）',
    is_minor      TINYINT      NOT NULL DEFAULT 0 COMMENT '是否未成年（数据单独保护）',
    guardian_id   BIGINT       NULL COMMENT '监护人档案ID（家长监护场景）',
    risk_tag      VARCHAR(20)  NOT NULL DEFAULT 'none' COMMENT '风控标签：none|shared_device|studio|other',
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (id),
    KEY idx_mobile (primary_mobile),
    KEY idx_level (player_level)
) ENGINE=InnoDB COMMENT='玩家档案';

-- 身份关联表：账号/手机号/微信/设备 → 玩家档案
-- 【幂等】(idem_type, idem_value) 唯一：同一标识永远只绑一个玩家
CREATE TABLE identity_link (
    id         BIGINT      NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    player_id  BIGINT      NOT NULL COMMENT '玩家档案ID',
    idem_type  VARCHAR(16) NOT NULL COMMENT 'account|mobile|wechat|device',
    idem_value VARCHAR(128) NOT NULL COMMENT '标识值（账号ID/手机号/OpenID/设备指纹）',
    bound_by   VARCHAR(64) NOT NULL COMMENT 'auto|player_claim|manual_merge',
    created_at DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_idem (idem_type, idem_value),
    KEY idx_player (player_id)
) ENGINE=InnoDB COMMENT='身份归一关联';

-- ------------------------------------------------------------
-- 二、会话与消息域（阶段三~四：进入客服/AI 前置）
-- ------------------------------------------------------------

-- 会话表
-- 【幂等】uk_session_window：账号+渠道+活跃窗口唯一，重复初始化复用原会话
CREATE TABLE session (
    id          VARCHAR(64) NOT NULL COMMENT '会话ID',
    player_id   BIGINT      NOT NULL COMMENT '玩家档案ID',
    channel     VARCHAR(16) NOT NULL COMMENT 'game_h5|aihelp|xiaozhushou|mp|web',
    status      VARCHAR(16) NOT NULL DEFAULT 'active' COMMENT 'active|pending_agent|with_agent|closed',
    idem_window VARCHAR(32) NOT NULL COMMENT '活跃窗口（如 2026120410）',
    summary     JSON        NULL COMMENT '转人工时的 AI 会话摘要',
    created_at  DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    closed_at   DATETIME    NULL COMMENT '关闭时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_session_window (player_id, channel, idem_window, status),
    KEY idx_player_status (player_id, status)
) ENGINE=InnoDB COMMENT='会话';

-- 消息表（统一消息模型，全渠道共用）
-- 【幂等】uk_client_seq：会话+客户端序号唯一，弱网重发不产生重复消息
-- 【索引】idx_session_msg 支持按最后消息 ID 增量拉取
CREATE TABLE message (
    id          VARCHAR(64) NOT NULL COMMENT '消息ID',
    session_id  VARCHAR(64) NOT NULL COMMENT '会话ID',
    sender      VARCHAR(10) NOT NULL COMMENT 'player|ai|agent|system',
    msg_type    VARCHAR(10) NOT NULL COMMENT 'text|image|event',
    content     TEXT        NOT NULL COMMENT '消息内容',
    idem_seq    VARCHAR(64) NOT NULL COMMENT '客户端序号（幂等键）',
    created_at  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_client_seq (session_id, idem_seq),
    KEY idx_session_msg (session_id, created_at)
) ENGINE=InnoDB COMMENT='统一消息';

-- 快捷入口配置
CREATE TABLE quick_entry (
    id       INT          NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    title    VARCHAR(32)  NOT NULL COMMENT '标题',
    icon     VARCHAR(128) NOT NULL COMMENT '图标地址',
    intent   VARCHAR(32)  NOT NULL COMMENT '点击等价于携带该意图发消息',
    sort_no  INT          NOT NULL DEFAULT 0 COMMENT '排序号',
    enabled  TINYINT      NOT NULL DEFAULT 1 COMMENT '是否启用',
    PRIMARY KEY (id)
) ENGINE=InnoDB COMMENT='首页快捷入口';

-- 证据草稿（收证中途退出续填，保留 7 天由清理任务删除）
CREATE TABLE evidence_draft (
    id         VARCHAR(64) NOT NULL COMMENT '主键ID',
    session_id VARCHAR(64) NOT NULL COMMENT '会话ID',
    intent     VARCHAR(32) NOT NULL COMMENT '意图类型',
    fields     JSON        NOT NULL COMMENT '已收集字段',
    expire_at  DATETIME    NOT NULL COMMENT '过期时间',
    created_at DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_session (session_id),
    KEY idx_expire (expire_at)
) ENGINE=InnoDB COMMENT='证据收集草稿';

-- 附件（预签名直传对象存储，此处存元数据）
-- 【安全】hash 用于防篡改比对；敏感扫描不通过即删
CREATE TABLE attachment (
    id          BIGINT       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    session_id  VARCHAR(64)  NULL COMMENT '会话ID',
    ticket_id   VARCHAR(64)  NULL COMMENT '工单号',
    uploader    VARCHAR(64)  NOT NULL COMMENT '上传者',
    oss_path    VARCHAR(256) NOT NULL COMMENT '对象存储路径',
    file_hash   CHAR(64)     NOT NULL COMMENT 'SHA-256',
    size        INT          NOT NULL COMMENT '文件大小（字节）',
    status      VARCHAR(12)  NOT NULL DEFAULT 'ok' COMMENT 'ok|blocked|deleted',
    created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_ticket (ticket_id),
    KEY idx_hash (file_hash)
) ENGINE=InnoDB COMMENT='附件';

-- ------------------------------------------------------------
-- 三、工单域（阶段五~十：核心）
-- ------------------------------------------------------------

-- 工单主表
-- 【索引】idx_status_priority 队列扫描；idx_player_history 玩家历史；
--         idx_assignee_status 我的工单；idx_created_status 自动关单扫描
-- 【并发】version 乐观锁：状态条件更新必带
-- 【幂等】建单靠 idempotent_key 表，本表不含幂等列
CREATE TABLE ticket (
    id           VARCHAR(64) NOT NULL COMMENT 'TK+时间戳+随机段',
    player_id    BIGINT      NOT NULL COMMENT '玩家档案ID',
    type         VARCHAR(32) NOT NULL COMMENT 'account|ban|recharge|refund|bug|report|activity|guardian|complaint|other',
    channel      VARCHAR(16) NOT NULL COMMENT '来源渠道',
    status       VARCHAR(20) NOT NULL DEFAULT 'CREATED'
                 COMMENT 'CREATED|QUEUED|ASSIGNED|PROCESSING|PENDING_PLAYER|ESCALATED|RESOLVED|CLOSED|CANCELLED',
    version      BIGINT      NOT NULL DEFAULT 1 COMMENT '乐观锁版本号',
    assignee     VARCHAR(64) NULL COMMENT '处理人，QUEUED 时必须为 NULL',
    priority     INT         NOT NULL DEFAULT 0 COMMENT '路由优先级分（含老化加分）',
    high_risk    TINYINT     NOT NULL DEFAULT 0 COMMENT '解封/退款/重大投诉=1，进审批流',
    reopen_count INT         NOT NULL DEFAULT 0 COMMENT '重开次数，>3 强制主管',
    fields       JSON        NULL COMMENT '按模板的业务字段（角色ID/订单号等）',
    sla_snapshot JSON        NULL COMMENT '创建时的 SLA 配置快照（新工单生效型配置）',
    session_id   VARCHAR(64) NULL COMMENT '会话ID',
    call_id      VARCHAR(64) NULL COMMENT 'CTI通话ID',
    created_by   VARCHAR(64) NOT NULL COMMENT '创建人',
    updated_by   VARCHAR(64) NULL COMMENT '最后操作人',
    created_at   DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at   DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    resolved_at  DATETIME    NULL COMMENT 'RESOLVED 时刻，玩家确认窗口/自动关单起算点',
    PRIMARY KEY (id),
    KEY idx_status_priority (status, priority),
    KEY idx_player_history (player_id, created_at),
    KEY idx_assignee_status (assignee, status),
    KEY idx_created_status (created_at, status)
) ENGINE=InnoDB COMMENT='工单主表';

-- 幂等键登记表
-- 【幂等】主键即业务唯一键；并发插入冲突=Duplicated，调用方回查 biz_id
CREATE TABLE idempotent_key (
    biz_type   VARCHAR(32)  NOT NULL COMMENT 'ticket_create|notify_send|approval_action|handoff|confirm|reopen',
    idem_key   VARCHAR(128) NOT NULL COMMENT '幂等键',
    biz_id     VARCHAR(64)  NOT NULL COMMENT '首次执行生成的业务ID',
    created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (biz_type, idem_key)
) ENGINE=InnoDB COMMENT='幂等键登记表';

-- 工单事件 outbox 表
-- 【消息队列】事务内落库，消费者投递 Kafka 后置 published=1；事件不丢
CREATE TABLE ticket_event (
    id         BIGINT      NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    ticket_id  VARCHAR(64) NOT NULL COMMENT '工单号',
    event_type VARCHAR(32) NOT NULL COMMENT 'created|assigned|status_changed|resolved|reopened|closed',
    payload    JSON        NOT NULL COMMENT '事件内容(JSON)',
    published  TINYINT     NOT NULL DEFAULT 0 COMMENT '是否已投递Kafka(0否/1是)',
    created_at DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_unpublished (published, id)
) ENGINE=InnoDB COMMENT='工单事件 outbox';

-- 工单类型配置（类型驱动模板/SLA/路由/高风险标记）
CREATE TABLE ticket_type_config (
    type        VARCHAR(32) NOT NULL COMMENT '类型',
    name        VARCHAR(32) NOT NULL COMMENT '名称',
    high_risk   TINYINT     NOT NULL DEFAULT 0 COMMENT '是否高风险(1进审批流)',
    skill_group VARCHAR(32) NOT NULL COMMENT '默认路由技能组',
    base_priority INT       NOT NULL DEFAULT 0 COMMENT '类型基础优先级分',
    field_template JSON     NOT NULL COMMENT '字段清单+必收证据（建单校验依据）',
    enabled     TINYINT     NOT NULL DEFAULT 1 COMMENT '是否启用',
    updated_by  VARCHAR(64) NULL COMMENT '最后操作人',
    PRIMARY KEY (type)
) ENGINE=InnoDB COMMENT='工单类型配置';

-- SLA 配置（按类型；ticket.sla_snapshot 建单时快照）
CREATE TABLE sla_config (
    type              VARCHAR(32) NOT NULL COMMENT '类型',
    first_resp_limit  INT         NOT NULL COMMENT '首次响应时限（秒）',
    resolve_limit     INT         NOT NULL COMMENT '解决时限（秒）',
    warning_ratio     DECIMAL(3,2) NOT NULL DEFAULT 0.25 COMMENT '预警点（剩余比例）',
    updated_by        VARCHAR(64) NULL COMMENT '最后操作人',
    PRIMARY KEY (type)
) ENGINE=InnoDB COMMENT='SLA 配置（新工单生效型）';

-- 优先级规则配置（BR-04：老化与高优占比为强制项）
CREATE TABLE priority_config (
    id                 INT         NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    level_bonus        JSON        NOT NULL COMMENT '玩家等级加成映射',
    aging_step_seconds INT         NOT NULL DEFAULT 300 COMMENT '每等待N秒加1分',
    high_risk_capacity_pct INT     NOT NULL DEFAULT 60 COMMENT '高优队列最大占比%，强制不可关闭',
    updated_by         VARCHAR(64) NULL COMMENT '最后操作人',
    PRIMARY KEY (id)
) ENGINE=InnoDB COMMENT='优先级规则';

-- 审批权限矩阵（BR-07：类型×金额档×玩家等级→层级链；未覆盖组合走最高层级）
CREATE TABLE approval_matrix (
    id           BIGINT      NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    ticket_type  VARCHAR(32) NOT NULL COMMENT '工单类型',
    amount_min   DECIMAL(12,2) NOT NULL DEFAULT 0 COMMENT '金额下限（元），解封类填 0',
    amount_max   DECIMAL(12,2) NOT NULL DEFAULT 99999999 COMMENT '金额上限',
    player_level VARCHAR(20) NOT NULL COMMENT 'normal|vip|svip',
    level_chain  JSON        NOT NULL COMMENT '审批层级链，如 ["supervisor_review","final_approval","countersign"]',
    enabled      TINYINT     NOT NULL DEFAULT 1 COMMENT '是否启用',
    updated_by   VARCHAR(64) NULL COMMENT '最后操作人',
    PRIMARY KEY (id),
    KEY idx_type_level (ticket_type, player_level)
) ENGINE=InnoDB COMMENT='审批权限矩阵（修改需双人复核）';

-- ------------------------------------------------------------
-- 四、坐席与路由域（阶段六~七）
-- ------------------------------------------------------------

-- 坐席
CREATE TABLE agent (
    id            VARCHAR(64) NOT NULL COMMENT '主键ID',
    name          VARCHAR(64) NOT NULL COMMENT '名称',
    role          VARCHAR(16) NOT NULL COMMENT 'agent|agent2|supervisor|approver|qa|kbops|analyst',
    status        VARCHAR(12) NOT NULL DEFAULT 'offline' COMMENT 'ready|busy|rest|offline',
    max_online    INT         NOT NULL DEFAULT 5 COMMENT '在线并发上限',
    phone_enabled TINYINT     NOT NULL DEFAULT 1 COMMENT '电话接听开关(1开/0关)',
    current_load  INT         NOT NULL DEFAULT 0 COMMENT '当前处理数（对账任务校准）',
    last_heartbeat DATETIME   NULL COMMENT '60秒无心跳强制 offline',
    PRIMARY KEY (id),
    KEY idx_status (status)
) ENGINE=InnoDB COMMENT='坐席';

-- 技能组与成员（路由的匹配依据）
CREATE TABLE skill_group (
    id    INT         NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    code  VARCHAR(32) NOT NULL COMMENT 'line1|line2|account_sec|recharge_fin|tech|risk|activity|minor_protect',
    name  VARCHAR(32) NOT NULL COMMENT '名称',
    PRIMARY KEY (id),
    UNIQUE KEY uk_code (code)
) ENGINE=InnoDB COMMENT='技能组';

CREATE TABLE agent_skill (
    agent_id    VARCHAR(64) NOT NULL COMMENT '坐席ID',
    group_id    INT         NOT NULL COMMENT '技能组ID',
    skill_level TINYINT     NOT NULL DEFAULT 1 COMMENT '技能等级',
    PRIMARY KEY (agent_id, group_id),
    KEY idx_group (group_id)
) ENGINE=InnoDB COMMENT='坐席-技能组关系';

-- ------------------------------------------------------------
-- 五、审批域（阶段八）
-- ------------------------------------------------------------

-- 审批单
-- 【索引】idx_level_status 待办查询；链上位次 level_index 决定当前该谁审
-- 【幂等】审批动作幂等键在 idempotent_key 表（biz_type=approval_action）
CREATE TABLE approval (
    id           VARCHAR(64)  NOT NULL COMMENT '审批单号',
    ticket_id    VARCHAR(64)  NOT NULL COMMENT '工单号',
    level        VARCHAR(20)  NOT NULL COMMENT 'supervisor_review|final_approval|countersign',
    level_index  INT          NOT NULL COMMENT '链上位次，从0开始',
    amount_tier  VARCHAR(20)  NOT NULL COMMENT '金额档',
    player_level VARCHAR(20)  NOT NULL COMMENT '玩家等级',
    conclusion   TEXT         NOT NULL COMMENT '坐席结论',
    action       VARCHAR(16)  NULL COMMENT 'pass|reject|need_more|return_back',
    opinion      TEXT         NULL COMMENT '审批意见',
    basis        TEXT         NULL COMMENT '审批依据',
    operator     VARCHAR(64)  NULL COMMENT '操作人',
    deadline     DATETIME     NULL COMMENT '复核2h/终审4h（延迟队列检查点）',
    created_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (id),
    KEY idx_ticket (ticket_id),
    KEY idx_level_status (level, action, deadline)
) ENGINE=InnoDB COMMENT='高风险审批单';

-- ------------------------------------------------------------
-- 六、通知域（阶段九）
-- ------------------------------------------------------------

-- 通知任务（状态独立于工单）
-- 【幂等】uk_idem：工单+类型唯一，重复触发只建一次
-- 【索引】idx_retry 扫描待重试任务
CREATE TABLE notify_task (
    id            VARCHAR(64) NOT NULL COMMENT '主键ID',
    ticket_id     VARCHAR(64) NOT NULL COMMENT '工单号',
    type          VARCHAR(20) NOT NULL COMMENT 'resolve|approval|pending_material|reject',
    channel       VARCHAR(16) NOT NULL COMMENT 'in_game|sms',
    status        VARCHAR(12) NOT NULL DEFAULT 'PENDING' COMMENT 'PENDING|SENDING|SENT|FAILED|NO_NEED',
    idem_key      VARCHAR(128) NOT NULL COMMENT '幂等键',
    retry_count   INT         NOT NULL DEFAULT 0 COMMENT '已重试次数',
    next_retry_at DATETIME    NULL COMMENT '退避 1min/5min/30min',
    fail_reason   VARCHAR(256) NULL COMMENT '失败原因',
    operator      VARCHAR(64) NULL COMMENT '人工兜底触达时的操作人',
    sent_at       DATETIME    NULL COMMENT '发送时间',
    created_at    DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_idem (idem_key),
    KEY idx_retry (status, next_retry_at),
    KEY idx_ticket (ticket_id)
) ENGINE=InnoDB COMMENT='通知任务';

-- 外呼回访任务（P1）
CREATE TABLE outbound_task (
    id           VARCHAR(64) NOT NULL COMMENT '主键ID',
    ticket_id    VARCHAR(64) NOT NULL COMMENT '工单号',
    purpose      VARCHAR(32) NOT NULL COMMENT 'unsatisfied_confirm|quality_callback',
    assignee     VARCHAR(64) NULL COMMENT '指派坐席',
    call_status  VARCHAR(16) NOT NULL DEFAULT 'pending' COMMENT 'pending|connected_satisfied|connected_unsatisfied|no_answer',
    retry_count  INT         NOT NULL DEFAULT 0 COMMENT '已重试次数',
    created_at   DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_ticket (ticket_id)
) ENGINE=InnoDB COMMENT='外呼回访';

-- 通话记录（400 电话，v1.1）
CREATE TABLE call_record (
    id           VARCHAR(64) NOT NULL COMMENT 'CTI callId',
    caller       VARCHAR(20) NOT NULL COMMENT '主叫号码',
    player_id    BIGINT      NULL COMMENT '身份归一后可空（陌生来电）',
    ivr_path     VARCHAR(64) NULL COMMENT '按键轨迹',
    ticket_id    VARCHAR(64) NULL COMMENT '关联/升级的工单',
    recording_url VARCHAR(256) NULL COMMENT '加密对象存储地址',
    duration     INT         NULL COMMENT '通话时长(秒)',
    started_at   DATETIME    NULL COMMENT '通话开始时间',
    ended_at     DATETIME    NULL COMMENT '通话结束时间',
    created_at   DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_player (player_id, started_at),
    KEY idx_ticket (ticket_id)
) ENGINE=InnoDB COMMENT='通话记录';

-- ------------------------------------------------------------
-- 七、审计与核验域（贯穿全程）
-- ------------------------------------------------------------

-- 审计日志（只追加！应用账号仅 INSERT/SELECT 权限）
-- 【索引】按对象与操作人检索
CREATE TABLE audit_log (
    id         BIGINT       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    operator   VARCHAR(64)  NOT NULL COMMENT '操作人',
    role       VARCHAR(16)  NOT NULL COMMENT 'player|ai|agent|supervisor|approver|qa|kbops|system',
    action     VARCHAR(64)  NOT NULL COMMENT 'ticket_create|ticket_transition|ticket_claim|approval|identity_bind|identity_merge|sensitive_unlock|verify_fail|ai_block|notify_send|agent_status|config_change',
    object     VARCHAR(128) NOT NULL COMMENT '操作对象',
    before_val JSON         NULL COMMENT '变更前值(JSON)',
    after_val  JSON         NULL COMMENT '变更后值(JSON)',
    channel    VARCHAR(16)  NULL COMMENT '来源渠道',
    idem_key   VARCHAR(128) NULL COMMENT '事件幂等键，重投去重',
    created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_object (object, created_at),
    KEY idx_operator (operator, created_at)
) ENGINE=InnoDB COMMENT='审计日志（只追加）';

-- 高敏字段分级配置
CREATE TABLE sensitive_field_config (
    id          INT         NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    field_name  VARCHAR(64) NOT NULL COMMENT 'recharge_detail|ban_reason|order_detail',
    level       VARCHAR(8)  NOT NULL COMMENT 'low|high',
    verify_items JSON       NOT NULL COMMENT '核验要素（如手机号后四位+最近订单金额）',
    PRIMARY KEY (id),
    UNIQUE KEY uk_field (field_name)
) ENGINE=InnoDB COMMENT='高敏字段分级';

-- 高敏核验记录（令牌会话级；锁定状态在 Redis，此处留审计依据）
CREATE TABLE verify_log (
    id          BIGINT      NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    agent_id    VARCHAR(64) NOT NULL COMMENT '坐席ID',
    player_id   BIGINT      NOT NULL COMMENT '玩家档案ID',
    result      VARCHAR(8)  NOT NULL COMMENT 'pass|fail',
    fields      JSON        NOT NULL COMMENT '本次核验字段',
    token_id    VARCHAR(64) NULL COMMENT '通过时签发的解锁令牌ID',
    created_at  DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_agent_player (agent_id, player_id, created_at)
) ENGINE=InnoDB COMMENT='高敏核验记录';

-- ------------------------------------------------------------
-- 八、知识库与质检域（阶段十一）
-- ------------------------------------------------------------

-- 知识库版本（AI 直答与坐席话术的答案来源，只允许已发布版本）
CREATE TABLE kb_version (
    id        INT         NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    version   INT         NOT NULL COMMENT '版本号',
    status    VARCHAR(12) NOT NULL DEFAULT 'draft' COMMENT 'draft|published|rolled_back',
    published_by VARCHAR(64) NULL COMMENT '发布人',
    published_at DATETIME NULL COMMENT '发布时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_version (version)
) ENGINE=InnoDB COMMENT='知识库版本';

CREATE TABLE kb_entry (
    id          BIGINT       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    kb_version  INT          NOT NULL COMMENT '所属版本',
    intent      VARCHAR(32)  NOT NULL COMMENT '意图类型',
    question    VARCHAR(256) NOT NULL COMMENT '问题',
    answer      TEXT         NOT NULL COMMENT '只允许标准答案，禁止模型生成',
    enabled     TINYINT      NOT NULL DEFAULT 1 COMMENT '是否启用',
    PRIMARY KEY (id),
    KEY idx_version_intent (kb_version, intent)
) ENGINE=InnoDB COMMENT='知识库条目';

-- 质检任务（智能初筛 + 人工复核）
CREATE TABLE qc_task (
    id          BIGINT       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    ticket_id   VARCHAR(64)  NOT NULL COMMENT '工单号',
    source      VARCHAR(12)  NOT NULL COMMENT 'auto_rule|manual_sample',
    rule_hits   JSON         NULL COMMENT '命中的规则与证据片段',
    score       DECIMAL(4,1) NULL COMMENT '人工评分',
    status      VARCHAR(16)  NOT NULL DEFAULT 'pending' COMMENT 'pending|scored|appealed|settled',
    appeal_reason TEXT       NULL COMMENT '申诉理由',
    verdict     VARCHAR(16)  NULL COMMENT '维持|改判',
    created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_ticket (ticket_id),
    KEY idx_status (status)
) ENGINE=InnoDB COMMENT='质检任务';

-- 看板预聚合表（分钟级统计任务写入，看板只读此表 + 只读副本）
-- 【索引】维度联合索引，支持下钻
CREATE TABLE stats_daily (
    stat_date       DATE        NOT NULL COMMENT '统计日期',
    dimension       VARCHAR(32) NOT NULL COMMENT 'overall|type|channel|group',
    dim_value       VARCHAR(32) NOT NULL DEFAULT 'all' COMMENT '维度值',
    session_count   INT         NOT NULL DEFAULT 0 COMMENT '会话量',
    ai_resolve_rate DECIMAL(5,2) NULL COMMENT 'AI 自助解决率%',
    sla_reach_rate  DECIMAL(5,2) NULL COMMENT '首次响应达标率%',
    ontime_rate     DECIMAL(5,2) NULL COMMENT '按时解决率%',
    reopen_rate     DECIMAL(5,2) NULL COMMENT '重开率%',
    csat_avg        DECIMAL(3,2) NULL COMMENT '满意度',
    PRIMARY KEY (stat_date, dimension, dim_value)
) ENGINE=InnoDB COMMENT='看板预聚合';

-- 敏感词表（DFA 构建源，进程内内存匹配）
CREATE TABLE sensitive_word (
    id    BIGINT      NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    word  VARCHAR(64) NOT NULL COMMENT '敏感词',
    level VARCHAR(12) NOT NULL COMMENT 'block|alert',
    PRIMARY KEY (id),
    UNIQUE KEY uk_word (word)
) ENGINE=InnoDB COMMENT='敏感词';
