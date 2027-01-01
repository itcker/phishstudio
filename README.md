# PhishStudio · 企业钓鱼演练平台

PhishStudio（企业钓鱼演练平台）基于 [gophish](https://github.com/gophish/gophish) 开源钓鱼框架二次开发，专为企业安全意识培训与钓鱼演练场景设计。

## 功能特性

- **全中文界面**：管理后台、API 响应、提示信息全面中文化
- **亮/暗主题 + 品牌主题色**：亮暗双主题自动记住偏好，另有青/蓝/绿/火橙/玫红 5 套品牌色一键切换
- **白标品牌定制**：config.json 配置产品名 / logo / 页脚版权 / 登录页联系信息，私有化部署时客户看到自己的品牌而非平台默认
- **系统级使用指引**：新手导览沿真实演练工作流（授权 → 建组 → 模板 → 发信 → 活动）跨页逐步引导，首次登录自动提示；13 个关键页面各配 2-3 步页内指引，导航栏 ❓ 按钮随时打开
- **AI 智能功能**：
  - AI 生成钓鱼邮件（支持场景、行业、语气配置）
  - AI 生成安全培训页面（含配套测验题）
  - AI 邮件质量评分（五维度评估，给出改进建议）
  - AI 活动智能分析（自动生成演练报告）
  - AI 安全问答助手（导航栏入口，对话式安全咨询）
- **预置模板库**：邮件模板（20 套，含 2 套附件演练）、钓鱼页面（9 套）、培训页面（5 套），分类浏览、在线预览、一键导入；导入钓鱼页面时自动挂接配套培训页（中招提交凭据后原地播放教育内容）
- **附件行为演练**：演练附件经平台追踪下载按钮分发（非真实邮件附件），下载/打开/执行全程记录；附件打开后自动切换安全教育页，零可执行代码。内置 2 套预设——电子发票（初级）、安全补丁（中级）
- **Basic Auth 前置防护**：管理后台一键开启 Basic Auth，凭据可配置，仅保护管理端
- **多模型支持**：通过 OpenAI 兼容 API 接入 DeepSeek / 通义千问 / 智谱 / Moonshot 等国产大模型
- **钓鱼邮件管理**：邮件模板导入导出、CKEditor 富文本编辑
- **钓鱼页面管理**：页面克隆、自定义 HTML 编辑、凭证捕获、可关联培训页面
- **安全培训页面**：富文本编辑 + JSON 测验题，员工中招后强制学习
- **中招自动派训**：活动结果页一键向中招人员（已点击 / 已提交 / 已打开或执行演练附件）派发培训邮件，人工确认后发送；员工打开培训链接记「已查看」，完成随堂小测记「已完成」，结果页含培训漏斗统计
- **培训完成证书**：完成培训测验后生成可打印的完成证书（校验「培训已完成」事件防伪造，含水印、测验得分、活动名、颁发日期，支持打印 / 另存）
- **目标用户管理**：CSV 导入（含中文模板）、用户组管理、LDAP/AD 用户同步（连接企业目录按部门自动生成目标组，重复同步刷新成员）
- **发送配置管理**：SMTP 发送配置、IMAP 回复监控、发信健康检查（SPF / DMARC / MX / PTR / RBL 黑名单评分与修复建议）、EICAR 防护通道检验（下发无害标准测试样本，经发信通道投递验证邮件网关/终端杀软拦截是否真的生效）
- **凭据报表**：演练捕获凭据的专项分析——密码强度四档分布（弱口令占比）、风险模式识别（常见弱口令 / 键盘序列 / 纯数字 / 与账号相同 / 多人共用）、按日捕获趋势；明细密码默认打码（点击切换），CSV 导出（Excel 中文不乱码）；仅管理员可见，查看与导出全程记审计
- **活动管理**：定时发送、发送截止、实时状态追踪、详细结果分析、草稿工作流（草稿默认不进发送队列，管理员人工 ▶ 启动才对外发信）、送达率统计（退信 NDR 自动识别）与一键演练报告（打印 / PDF / Word）
- **仪表盘**：五项核心指标实时刷新；演练趋势面板（凭据分析 / 成功率趋势切换）、终端分析（中招系统 / 浏览器占比）、最新动态（业务事件倒序、自动过滤访问日志）、活动风险榜 TOP5、服务器资源状态条
- **Webhook 集成**：事件推送到外部系统
- **通知告警**：钉钉 / 企业微信机器人推送演练事件
- **邮件分析**：上传 .eml 原文出规则风险报告（SPF/DKIM/DMARC、发件链路、链接/附件风险、平台活动比对），可附 AI 深度研判
- **举报自动甄别**：IMAP 监控识别非本平台的举报邮件，规则评分后经钉钉/企业微信实时告警
- **复测对比**：同批目标前后两场演练四象限对比（改善/顽固/复发），改善率量化培训成效
- **管理员 TOTP 双因素**：登录动态口令（RFC 6238，Google/Microsoft Authenticator 兼容），账户设置自助绑定，支持扫码添加（弹窗显示 otpauth:// 二维码，Google / Microsoft Authenticator 直接扫描）
- **每日自动备份**：SQLite 在线快照（VACUUM INTO）每日 03:30 自动备份、保留 14 份自动轮转
- **弱口令整改跟踪**：凭据报表按目标标记 未处理→已通知→已整改，第二条整改闭环
- **文档中心**：演练授权书生成器——表单填写、A4 实时预览、一键下载 Word，可关联平台活动自动预填（发起真实演练前的合规准备）
- **审计日志**：管理端敏感操作全程留痕（创建/修改/删除/启动演练/重置密钥等），区分 Web / API 来源，管理员可查（含操作者、IP、User-Agent）
- **用户权限管理**：多用户、角色权限控制

## 界面截图

|  |  |
| :---: | :---: |
| ![仪表盘](docs/screenshots/dashboard.png) | ![钓鱼活动](docs/screenshots/campaigns.png) |
| 仪表盘 | 钓鱼活动 |
| ![预置模板库](docs/screenshots/template_lib.png) | ![培训页面](docs/screenshots/training.png) |
| 预置模板库 | 培训页面 |
| ![凭据报表](docs/screenshots/credentials.png) | ![邮件分析](docs/screenshots/eml.png) |
| 凭据报表 | 邮件分析 |
| ![AI 配置](docs/screenshots/ai_settings.png) | ![AI 生成邮件](docs/screenshots/ai_generate_email.png) |
| AI 配置 | AI 生成邮件 |

## 系统要求

- Windows / Linux 操作系统
- Go 1.26+ （源码编译时需要，go.mod 指令为 go 1.26）
- Node.js 10+ （前端构建时需要）
- CGO 编译环境（SQLite3 依赖）

## 快速开始

### 从源码运行（开发模式）

```bash
# 1. 构建前端资源（dist 目录被 gitignore，但会通过 go:embed 打进二进制；
#    全新 clone 后必须先执行，否则编译产物里的管理界面 JS/CSS 会 404）
npm ci
npm run build

# 2. 运行（需要 CGO 环境，Windows 可用 w64devkit）
go run .

# 或直接编译
go build -o gophish.exe .
```

首次启动会在控制台输出随机生成的初始管理员密码，请立即登录并在设置中修改。

### 访问地址

| 服务 | 默认地址 | 说明 |
|------|----------|------|
| 管理后台 | `https://127.0.0.1:8443` | 界面管理入口 |
| 钓鱼页面服务 | `http://0.0.0.0:80` | 演练邮件中的追踪/落地页链接指向此端口 |

### Docker 运行

```bash
cp config.example.json config.json
mkdir -p data
# 编辑 config.json：admin_server.listen_url 改为 0.0.0.0:8443，
# db_path 改为 /app/data/gophish.db
docker compose up -d --build
```

初始管理员密码在首次启动时输出（`docker compose logs phishstudio` 查看）。

## 配置说明

编辑 `config.json` 进行配置：

```json
{
    "admin_server": {
        "listen_url": "127.0.0.1:8443",
        "use_tls": true,
        "cert_path": "gophish_admin.crt",
        "key_path": "gophish_admin.key",
        "basic_auth": {
            "enabled": false,
            "username": "admin",
            "password": "",
            "realm": "PhishStudio 管理后台"
        }
    },
    "phish_server": {
        "listen_url": "0.0.0.0:80",
        "use_tls": false
    },
    "db_name": "sqlite3",
    "db_path": "gophish.db",
    "ai": {
        "provider": "deepseek",
        "api_key": "你的API密钥",
        "model": "deepseek-chat",
        "base_url": "https://api.deepseek.com/v1",
        "max_tokens": 2048,
        "enabled": true,
        "timeout_seconds": 60
    }
}
```

> ⚠️ `basic_auth` 仅作用于管理后台（8443），**切勿**对钓鱼页面服务（80）启用任何形式的访问认证，否则员工打开钓鱼页面时会弹出认证框，导致演练穿帮。

### AI 配置

支持所有 OpenAI 兼容的 API 提供商：

| 提供商 | base_url | model 示例 |
|--------|----------|-----------|
| DeepSeek | `https://api.deepseek.com/v1` | `deepseek-chat` |
| 通义千问 | `https://dashscope.aliyuncs.com/compatible-mode/v1` | `qwen-turbo` |
| 智谱 | `https://open.bigmodel.cn/api/paas/v4` | `glm-4` |
| Moonshot | `https://api.moonshot.cn/v1` | `moonshot-v1-8k` |

`api_key` 为空时 AI 功能自动隐藏，不影响其他功能使用。

## 项目结构

```
├── ai/                  # AI 模块（DeepSeek 客户端、生成、评分、分析、聊天）
├── auth/                # Basic Auth 前置防护
├── config/              # 配置管理
├── context/             # 请求上下文
├── controllers/         # HTTP 控制器与路由
│   └── api/             # RESTful API 处理器
├── db/                  # 数据库迁移脚本（mysql 方言停在上游版本，仅 sqlite3 活跃）
├── dialer/              # SMTP 拨号器
├── emlcheck/             # 邮件安全分析（EML 头部/SPF/DKIM/附件解析）
├── imap/                # IMAP 回复监控
├── ldap/                 # 企业目录（LDAP/AD）客户端实现（接口定义在 models 侧）
├── logger/              # 日志管理
├── mailer/              # 邮件发送队列
├── middleware/          # 中间件（会话、认证、权限、CSRF）
├── models/              # 数据模型与业务逻辑（含预置模板库数据）
├── notifier/            # 钉钉 / 企业微信通知
├── report/              # 演练报告生成
├── seed/                # 演示数据填充工具（开发用：go run ./seed）
├── static/              # 前端静态资源（css/js 源文件 + dist 构建产物）
├── templates/           # HTML 模板
├── util/                # 工具函数
├── webhook/             # Webhook 集成
└── worker/              # 后台工作进程（定时活动调度）
```

## API 端点

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/campaigns/` | GET/POST | 活动管理 |
| `/api/campaigns/summary` | GET | 活动汇总（仪表盘） |
| `/api/campaigns/{id}/results` | GET | 活动详细结果 |
| `/api/campaigns/{id}/training/send` | POST | 向中招人员派发培训邮件 |
| `/api/templates/` | GET/POST | 邮件模板管理 |
| `/api/pages/` | GET/POST | 钓鱼页面管理 |
| `/api/training_pages/` | GET/POST | 培训页面管理 |
| `/api/groups/` | GET/POST | 目标组管理 |
| `/api/smtp/` | GET/POST | 发送配置管理 |
| `/api/smtp/{id}/health` | GET | 发信健康检查（SPF/DMARC/MX/PTR/RBL） |
| `/api/imap/enabled` | GET | IMAP 监控是否已配置（送达率提示用） |
| `/api/docs/authorization` | POST | 演练授权书生成（预览/下载） |
| `/api/ldap/` | GET/POST | 用户同步（LDAP/AD）配置 |
| `/api/ldap/test` | POST | 目录连接测试（返回前 5 条样例） |
| `/api/ldap/sync` | POST | 立即同步目录到目标组 |
| `/api/audit/` | GET | 审计日志查询（需系统权限） |
| `/api/imap/` | GET/POST | IMAP 监控配置 |
| `/api/webhooks/` | GET/POST | Webhook 管理 |
| `/api/users/` | GET/POST | 用户管理（需系统权限） |
| `/api/preset_templates/` | GET | 预置邮件模板库 |
| `/api/preset_pages/` | GET | 预置钓鱼页面库 |
| `/api/preset_training_pages/` | GET | 预置培训页面库 |
| `/api/preset_* /{id}/import` | POST | 预置模板一键导入 |
| `/api/basic_auth/` | GET | Basic Auth 状态 |
| `/api/basic_auth/update` | POST | Basic Auth 配置 |
| `/api/dashboard/activity` | GET | 仪表盘动态 |
| `/api/dashboard/victim-terminals` | GET | 中招终端分布（系统 × 浏览器聚合） |
| `/api/credentials/stats` | GET | 凭据聚合统计（仅计数无明文，需系统权限） |
| `/api/credentials/list` | GET | 凭据提交明细（含明文，需系统权限，记审计） |
| `/api/credentials/export` | GET | 凭据报表 CSV 导出（需系统权限，记审计） |
| `/api/eicar/download` | GET | EICAR 无害测试样本下载（需系统权限，记审计） |
| `/api/dashboard/group-risk` | GET | 分组（部门）风险排名 |
| `/api/dashboard/credential-feed` | GET | 最近凭据捕获流（脱敏无明文） |
| `/api/campaigns/{id}/retest-compare` | GET | 复测对比（改善率） |
| `/api/credentials/remediation` | POST | 弱口令整改状态更新（记审计） |
| `/api/totp/` 系列 | GET/POST | TOTP 双因素绑定与启停 |
| `/api/eml/analyze` | POST | .eml 邮件结构化分析 |
| `/api/eml/ai-analyze` | POST | .eml 邮件 AI 深度研判 |
| `/api/import/group` | POST | CSV 用户组导入 |
| `/api/import/site` | POST | 克隆目标网站 |
| `/api/ai/chat` | POST | AI 安全问答 |
| `/api/ai/generate-email` | POST | AI 生成钓鱼邮件 |
| `/api/ai/generate-training-page` | POST | AI 生成培训页面 |
| `/api/ai/score-email` | POST | AI 邮件评分 |
| `/api/ai/analyze-campaign` | POST | AI 活动分析 |

### 可选：终端地理数据（GeoLite2）

「终端分析」里的操作系统 / 归属 ASN 识别依赖 MaxMind GeoLite2 数据库（CC BY-SA 4.0）。
仓库不附带该数据，可自行下载到 `static/db/`：

```bash
export MAXMIND_LICENSE_KEY=<你的 MaxMind license key>
./scripts/download-geolite2.sh
```

未下载时平台可正常启动，仅该项展示为空。

## 开源版与完整版

本仓库为**开源基础版**：演练、培训闭环、凭据分析与报表等核心能力均已包含。以下为面向企业客户的运营增强模块，不在开源版内：

| 模块 | 说明 |
| --- | --- |
| 周期报告 | 周期管理层报告、报告定时投递 |
| 周期演练编排 | 按周期自动生成下一期演练草稿 |
| MCP 治理中心 | 面向自动化 / AI 控制器的管理接口 |
| 演示模式 | 只读演示账号，用于售前演示 |
| AI 辅助页面生成 | 按需求描述生成演练落地页 |
| 高仿真附件预设 | 进阶附件行为模拟场景 |

需要完整版能力、定制开发或授权演练支持的企业用户，可关注公众号 **「数字羲和」**，在后台留言或私信交流。

> 完整版仅面向已获得合法授权的安全培训与演练场景提供。

## 致谢

本项目基于 [gophish](https://github.com/gophish/gophish)（MIT License，Copyright (c) 2013-2020 Jordan Wright）二次开发。感谢 Gophish 社区提供的优秀基础。

设计与实现过程中，还参考、学习了以下开源项目的部分思路与实现，在此致谢：

- [ARL-Next](https://github.com/owl234/ARL-Next) — 资产测绘与攻击面管理平台
- [ApolloFish（阿波罗安全风险演练平台）](https://github.com/safe1024/apollofish) — PhishStudio


## 版权与许可

- 本项目（PhishStudio）整体以 **GNU AGPL-3.0** 发布（[LICENSE](LICENSE)），采用 **AGPL-3.0 + 商业授权** 双许可（详见 [NOTICE](NOTICE)），Copyright (c) 2026 itcker。
- 本项目基于 Gophish 二次开发：Gophish 原有部分 Copyright (c) 2013-2020 Jordan Wright，MIT License，其许可声明按合规要求保留于 [LICENSE-MIT](LICENSE-MIT)。
- 简单说：
  - 内部使用、修改、二次开发、学习：按 AGPL-3.0 自由使用；
  - 分发本软件，或把它改造成网络服务对外提供：须按 AGPL-3.0 公开你修改部分的源码；
  - 不愿开源、需闭源商用的：联系维护者获取商业授权（公众号「数字羲和」后台留言）。
- 再分发或修改后发布时，请保留 `LICENSE`、`LICENSE-MIT`、`NOTICE` 中的版权声明、上游来源链接与许可全文，不得删除或篡改。
- **商标**：项目名称、Logo 及配置中的品牌标识不随代码许可授权。不得使用它们暗示官方授权、认可或合作。
- 本项目与 Gophish 官方无从属关系，未获其认可或背书。
- 第三方数据：GeoLite2（可选，`scripts/download-geolite2.sh` 下载）由 MaxMind 提供，遵循 CC BY-SA 4.0；如再分发该数据须遵守其署名与相同方式共享要求。
