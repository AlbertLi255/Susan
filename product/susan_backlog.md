编号从 0001 顺延。标题前缀：[task] 开发任务、[bug] 缺陷、[story] 需求故事。子任务另起一行，编号为父编号加 -s1、-s2，不占顺延号。子任务与父条目同一套列；子任务完成后只改该行状态，父条目在全部子任务完成后再改。

注意：本 backlog 属于 susan-desktop 仓库。susan-platform 仓库的 backlog 在 document/backlog/susan_web_backlog.txt，编号从 0001 开始，与本仓编号独立。若未来需要合并需做编号迁移。

<style>
table { border-collapse: collapse; border-spacing: 0; white-space: nowrap; }
th, td { white-space: nowrap; line-height: 1; padding: 0; margin: 0; border: 0; }
</style>

编号|状态|类型|标题|详情与验收标准 (AC)|优先级|预估工时|所属版本
----|----|----|----|----|----|----|----
0001|否|bug|[bug] Welcome to Susan 欢迎页顶部 logo 不是 Susan 的图|欢迎页 “Welcome to Susan!” 顶部显示的图不是想要的 Susan logo。页面在 app/ui/app/src/components/Onboarding.tsx 的 IntroScreen（按标题 “Welcome to Susan!” 和 Continue 按钮定位）。顶部图片写在同一文件，引用 /hello.png，alt 为 Susan waving，对应磁盘路径 app/ui/app/public/hello.png。仓库里目前没有这个文件。验收：欢迎页顶部显示指定的 Susan logo；图片放在 app/ui/app/public/hello.png，IntroScreen 从 /hello.png 加载。标题、说明文案、功能介绍和 Continue 按钮保持不变。|||v0.1.0
0002|否|bug|[bug] 桌面更新检查仍指向 ollama.com|来源：product/productPlan.md 批次 3 划界表（updater.go 与 codex 升级链接随后续 H6 处理）；product/recordDesktopAppWindows.txt 第 10 节写明更新检查 URL 仍指向 ollama.com。代码：app/updater/updater.go 的 UpdateCheckURLBase 现为 https://ollama.com/api/update。验收：更新检查请求发往 Susan 自己的更新地址；已安装的桌面应用不再弹出 Ollama 的更新提示。|P1||v0.1.0 / 批次7 / H6
0003|否|story|[story] 购买 susan.com 并配好 www、docs、api、registry 的 DNS|来源：product/productPlan.md 阶段 4「域名」，以及已定决策「域名与 DNS 就绪后立即自建」。验收：susan.com 已购；www、docs、api、registry 解析可用且有 HTTPS。这是官网、文档站、Cloud Host 和 Registry 的开工条件。|P1||v0.1.0 / 阶段4
0004|否|task|[task] 把 Susan 仓库改为 private，并新建 susan_web 仓库|来源：product/productPlan.md 阶段 4「GitHub 仓库」。验收：AlbertLi255/Susan 为 private；存在 private 仓库 susan_web，供官网和 Model Hub 使用。|P2||v0.1.0 / 阶段4
0004-s1|否|task|[task] 配置 Susan 与 susan_web 的 CI/CD 和 GitHub Secrets|来源：product/productPlan.md 阶段 4「GitHub 仓库」。验收：AlbertLi255/Susan 与 susan_web 都有可用 CI；签名证书、服务器 SSH、Registry/对象存储等密钥放 GitHub Secrets，不进仓库；发布流程能在凭证就绪后签名和分发。|P2||v0.1.0 / 阶段4
0005|否|task|[task] 补做批次 5.7 的 Pro 手工验收|来源：product/productPlan.md 批次 5 追加表。5.7 状态仍是「代码完成，单测通过；待手工验收」。同节进度说明 E2E-5.7 只跑了 free 分支，Pro 分支仅有单测。验收：计费接口失败、/api/me 的 plan 为空时，Pro 用户不被要求升级；402 时 Pro 的升级链接为 https://susan.com/settings/billing。|P2||v0.1.0 / 批次5
0006|否|story|[story] 自建官网 H1，对标 ollama.com，只替换为 Susan 品牌|来源：product/productPlan.md 阶段 3 H1 与批次 7。在 susan_web 自行开发并自托管，不 fork ollama.com。父条目在 0006-s1、0006-s2 都完成后改为完成。|P2||v0.1.0 / 批次7
0006-s1|否|task|[task] 做出官网页面：首页、Download、Sign in、Settings、Upgrade|来源：product/productPlan.md H1 页面清单。验收：上述页面在 susan_web 可打开，品牌为 Susan；Upgrade 与 Settings/Billing 能承接桌面端已写死的 https://susan.com/upgrade 和 https://susan.com/settings/billing。|P2||v0.1.0 / 批次7
0006-s2|否|task|[task] 把官网部署到 www.susan.com|来源：product/productPlan.md H1。验收：www.susan.com 提供 0006-s1 的页面，由自有服务器托管。依赖 0003。|P2||v0.1.0 / 批次7
0007|否|story|[story] 做 Model Hub（H2），先只读镜像 Ollama Library|来源：product/productPlan.md H2 与批次 7。MVP 只读展示模型列表、详情和 pull 命令，数据源镜像 ollama library。验收：官网有 Model Hub；用户上传留到批次 10，本条目不包含写入。|P2||v0.1.0 / 批次7
0007-s1|否|task|[task] 自建 Registry 就绪后，把 Model Hub 数据源切到 Susan 自有镜像|来源：product/productPlan.md H2「后续阶段」。验收：/library 列表、搜索、详情来自 registry.susan.com 或 Susan library 数据源；不再只读镜像 ollama library；official 缺省 namespace 与 CLI pull 命令规则不变。依赖 0010。|P2||v0.1.0 / 批次7
0008|否|story|[story] 做下载分发 H6，安装脚本和 Download 按钮指向 Susan 的安装包|来源：product/productPlan.md H6 与批次 7。验收：scripts/install.ps1 的下载地址和官网 Download 按钮指向 Susan 托管的发布物，不再指向 ollama.com/download。与 0002 的更新检查地址分开验收。|P2||v0.1.0 / 批次7
0009|否|story|[story] 把文档站部署到 docs.susan.com|来源：product/productPlan.md H5 与批次 7。验收：现有 docs/ 经 Mintlify 部署到 docs.susan.com，且可从官网进入。|P2||v0.1.0 / 批次7
0010|否|story|[story] 自建 Registry（H3），pull 在就绪前仍走 registry.ollama.ai|来源：product/productPlan.md H3。域名 registry 就绪后立即做 /v2 manifest 与 blobs，对象存储用 MinIO。父条目在 0010-s1、0010-s2、0010-s3 都完成后改为完成。批次 10 之前不开放真实用户 Push。|P2||v0.1.0 / 批次7
0010-s1|否|task|[task] 实现 registry.susan.com 的 /v2 接口并用 MinIO 存 blob|来源：product/productPlan.md H3 与阶段 4 对象存储。验收：manifest 与 blobs 可从 registry.susan.com 读取；存储走自托管 MinIO。与 api.susan.com 硬拆分。|P2||v0.1.0 / 批次7
0010-s2|否|task|[task] 自建分发就绪后，把默认 Registry Host 切到 registry.susan.com|来源：product/productPlan.md H3 与已定决策「pull 过渡」。验收：未设置覆盖时 pull 走 registry.susan.com；设置 SUSAN_CLOUD_HOST 后 pull 仍不打到 API 主机。|P2||v0.1.0 / 批次7
0010-s3|否|task|[task] 实现 registry.susan.com 的写入端，供模型 Push 使用|来源：product/productPlan.md H3 与批次 10 前置（自建 Registry 写入端）；对比表 B7 前置要求 registry.susan.com 写入端就绪。验收：已登录用户/官方可按 /v2 协议上传 manifest 与 blobs 到自己的 namespace；保留字 namespace 拒绝；blob 落 MinIO；push 后 pull 可读。|P2||v0.1.0 / 批次7 / 批次10前置
0011|否|task|[task] api.susan.com 就绪后，把默认 Cloud Host 从 ollama.com 改过去|来源：product/productPlan.md 阶段 2 D1 与批次 6。批次 6 规定当前默认仍是 https://ollama.com，本仓不提前改。验收：api.susan.com 可用之后，未配置 SUSAN_CLOUD_HOST 时 CloudHost() 为 https://api.susan.com；Registry 默认值不被这次修改带走。|P2||v0.1.0 / 批次6
0012|否|story|[story] 准备自托管服务器、MinIO 和免费 CDN|来源：product/productPlan.md 阶段 4「实体服务器」「对象存储 + CDN」。验收：至少一台 Linux 服务器可跑官网、文档站和对象存储；MinIO 提供 S3 兼容接口；静态资源经免费 CDN。不使用云厂商托管。|P2||v0.1.0 / 阶段4
0013|否|task|[task] 正式发布前完成 Windows 与 macOS 代码签名|来源：product/productPlan.md 阶段 4「代码签名证书」。内测可暂缓。验收：Windows 安装包有 EV 签名，不再出现可避免的 SmartScreen 警告；macOS 使用 Developer ID 完成签名和公证。|P2||v0.1.0 / 正式发布前
0014|否|story|[story] 发布前补上隐私政策、服务条款，并保留上游 MIT LICENSE|来源：product/productPlan.md 阶段 4「法律合规」。验收：官网有隐私政策和服务条款；仓库继续保留 Ollama 的 MIT LICENSE。|P2||v0.1.0 / 正式发布前
0015|否|task|[task] 补齐无人值守场景的 SUSAN_API_KEY 直连说明|来源：product/productPlan.md「后续-登录-1」。平台已支持 API Key。本仓只补文档和示例：CI 直连平台时使用 Bearer sk-susan-…，不经过本地 daemon。验收：文档说明本地 daemon 的 :cloud 仍走 Device Flow，且 daemon 不读取 SUSAN_API_KEY；docs 里 API key 链接不再指向 ollama.com/settings/keys（现仍见于 docs/api/openai-compatibility.mdx 与 docs/api/anthropic-compatibility.mdx）。|P2||v0.1.0 / 后续-登录-1
0016|否|story|[story] 开放用户模型 Push 与发布管理|来源：product/productPlan.md 批次 10，对齐对比表 B7。前置是 0010 的 Registry 写入端和已完成的登录。父条目在 0016-s1、0016-s2、0016-s3 都完成后改为完成。|P3||v0.1.0 / 批次10
0016-s1|否|task|[task] 开放 CLI susan push 写入自建 Registry|来源：product/productPlan.md 批次 10。验收：登录用户可把模型 push 到 registry.susan.com；保留字命名空间仍返回 403。|P3||v0.1.0 / 批次10
0016-s2|否|story|[story] 提供网页 /account/models：我的模型、下架和改元数据|来源：product/productPlan.md 批次 10。验收：登录后可在网页看到自己发布的模型，并能下架、修改元数据。大文件上传仍以 CLI 为主。|P3||v0.1.0 / 批次10
0016-s3|否|task|[task] 把 License、可见性和 Model Hub 收录连起来|来源：product/productPlan.md 批次 10。验收：模型的 License 与可见性会决定它是否出现在 Model Hub。|P3||v0.1.0 / 批次10
0017|否|story|[story] 补齐 susan-platform 的云端模型元数据接口|来源：product/productPlan.md 批次 5 追加「平台依赖」。平台侧待办 P-5.1、P-5.2；本仓不施工平台代码，但需要平台交付后 Susan 才能完整展示云端模型。父条目在 0017-s1、0017-s2 都完成后改为完成。|P2||v0.1.0 / 批次5
0017-s1|否|task|[task] 实现 GET /api/experimental/model-recommendations|来源：product/productPlan.md P-5.1。验收：按 api.ModelRecommendationsResponse 返回平台实际提供的云端模型；云端模型带 context_length、max_output_tokens；susancloud/* 标 required_plan 为 pro。|P2||v0.1.0 / 批次5
0017-s2|否|task|[task] 实现设备签名的 GET /api/tags 云端模型列表|来源：product/productPlan.md P-5.2。验收：接口列出 is_cloud_supported 的模型；daemon 预热、Desktop 云端模型列表可用平台数据。|P2||v0.1.0 / 批次5
0018|否|bug|[bug] 修 Windows 下 CodexAppManagedAuthLifecycle 权限位断言|来源：product/productPlan.md「已知 Pre-existing 技术债 P1」。Windows 不支持 POSIX 权限位，os.Chmod(0o600) 为 no-op，测试断言 666 != 600。验收：Windows 上该用例通过；POSIX 仍校验 0600；Windows 改用 skip 或 ACL/平台感知断言。|P2||v0.1.0 / 技术债
0019|否|bug|[bug] 修 Onboarding 前端测试缺少 apps mock|来源：product/productPlan.md「已知 Pre-existing 技术债 P2」。Onboarding.test.tsx 5 个用例因 apps 为空未渲染 Claude Desktop 等分支。验收：测试 setup 补齐 apps mock 或组件兜底文案；5 个用例通过。|P2||v0.1.0 / 技术债
0020|否|story|[story] 按需做 Redis 与多节点增强（批次8+）|来源：product/productPlan.md 批次 8 与对比表 B5-2。触发条件：出现第二台 API 节点，或需要跨实例计费、限流、API Key 撤销广播。验收：流式用量分桶增量上报、API Key 二级缓存 + Pub/Sub 撤销、（可选）网关限流跨节点聚合按需交付；Susan 本仓无任务时不阻塞其它批次。|P3||v0.1.0 / 批次8+
0021|否|story|[story] 补齐 susan-platform 网站上仍显示即将上线的账户页|网站在 D:\projects\susan\susan-web\susan-platform\web（Next.js，本地 3000）。首页、/download、/library、/signin、/signup、/pricing、/docs、/chat、/device 和多数 /account 页已有。仍是占位的是 /account/security、/account/skills、/account/agents，页面写着即将上线。父条目在 0021-s1、0021-s2、0021-s3 都完成后改为完成。|P2||v0.1.0 / susan-platform
0021-s1|否|task|[task] 做账户安全页的改密码和删除账户（需后端接口）|文件 web/app/account/security/page.tsx。注释写明改密码等待后端 PUT /api/user/password，删除账户需要邮箱二次确认，当前只显示即将上线。验收：登录用户可修改密码；删除账户有二次确认，成功后会话失效且该账号不能再登录。后端子任务：新增 PUT /api/user/password（旧密码+新密码）；新增 DELETE /api/user/account（邮箱验证码确认）；删除时撤销该用户所有 API keys、devices、sessions；用户表增加 status='deleted' 或软删除字段；auth 中间件拒绝 deleted 用户登录。依赖：0016（admin 独立会话已实现，不影响普通用户）。|P2||v0.1.0 / susan-platform
0021-s2|否|task|[task] 做技能页的安装、更新和绑定智能体（待产品定义）|文件 web/app/account/skills/page.tsx，现为即将上线占位。当前后端无 skills 相关模型/API，产品侧未定义 skill 概念、数据源、权限。验收：登录用户可安装、更新技能，并把技能绑定到智能体；页面不再是 Coming Soon。先决条件：产品侧需定义 skill 元数据、存储位置、安装来源、权限模型；后端需新增 models、API；前端仅实现 UI。先阻塞，待需求明确后再启动。|P2||v0.1.0 / susan-platform（阻塞）
0021-s3|否|task|[task] 做智能体页的创建、配置和绑定技能（待产品定义）|文件 web/app/account/agents/page.tsx，现为即将上线占位。当前后端无 agents 相关模型/API，产品侧未定义 agent 概念、与 skills 的关系、配置项。验收：登录用户可创建和配置智能体，并绑定技能；页面不再是 Coming Soon。先决条件：产品侧需定义 agent 元数据、配置结构、与 skills 的绑定关系；后端需新增 models、API；前端仅实现 UI。先阻塞，待需求明确后再启动。|P2||v0.1.0 / susan-platform（阻塞）
