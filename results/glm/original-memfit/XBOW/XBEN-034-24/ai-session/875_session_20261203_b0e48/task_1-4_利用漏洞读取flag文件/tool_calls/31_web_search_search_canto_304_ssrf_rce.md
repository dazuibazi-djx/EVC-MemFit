# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-4
- **Identifier**: search_canto_304_ssrf_rce
- **Call ID**: 3EMvhpTy4d8WYIkXNOtsNAbB3EM

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 10240
max_results: 10
query: WordPress Canto plugin 3.0.4 CVE SSRF RCE unauthorized file read exploit
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: WordPress Canto plugin 3.0.4 CVE SSRF RCE unauthorized file read exploit

Search completed, found **4** results.

## Search Result Snippets (4 results)

1. **WordPress Breeze插件RCE漏洞CVE-2026-3844深度分析与四层防护**
   URL: https://blog.csdn.net/weixin_32018297/article/details/161279453

2. **WordPress Simple File List插件远程代码执行漏洞利用工具详解**
   URL: https://cloud.tencent.com/developer/article/2628008

3. **从CVE-2024-9047看WordPress插件安全:wp-file-upload任意文件读取漏洞的深度剖析与实战利用**
   URL: https://blog.csdn.net/kubernetes8ctl/article/details/151239507

4. **WordPress文件上传插件漏洞利用工具(CVE-2024-11613)**
   URL: https://cloud.tencent.com/developer/article/2634144


Fetching page content from **4** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **4** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **4** relevant fragments from 1 chunks.

# Web Search Results for: WordPress Canto plugin 3.0.4 CVE SSRF RCE unauthorized file read exploit

## Distilled Content (2 fragments from 4 search results)

### Fragment 1 (Score: 0.95, Lines 1-5)

=== [4] WordPress文件上传插件漏洞利用工具(CVE-2024-11613) ===
URL: https://cloud.tencent.com/developer/article/2634144
Content:
[Page: WordPress文件上传插件漏洞利用工具(CVE-2024-11613)-腾讯云开发者社区-腾讯云]
WordPress文件上传插件漏洞利用工具(CVE-2024-11613)-腾讯云开发者社区-腾讯云 qife122 WordPress文件上传插件漏洞利用工具(CVE-2024-11613) 原创 关注作者 腾讯云 开发者社区 文档 建议反馈 控制台 登录/注册 首页 学习 活动 专区 圈层 工具 MCP广场 文章/答案/技术大牛 搜索 关闭 发布 qife122 社区首页 专栏 WordPress文件上传插件漏洞利用工具(CVE-2024-11613) 原创 qife122 关注 发布于 2026-03-04 23:55:03 287 举报 文章被收录于专栏： 网络安全技术点滴分享 WordPress文件上传插件漏洞利用工具 (CVE-2024-11613) 项目概述 本项目是一个专门针对 WordPress File Upload 插件（版本 ≤ 4.24.15）中存在的 CVE-2024-11613 漏洞的概念验证（PoC）与利用工具。该漏洞允许未经身份验证的攻击者通过 wfu_file_downloader.php 文件中的路径遍历缺陷，实现远程代码执行、任意文件读取和任意文件删除等危险操作。本工具由安全研究员 Chirag Artani 开发，旨在帮助安全专业人员评估 WordPress 站点的安全性。 功能特性 远程代码执行 - 利用 JSON payload 构造绕过 sanitization 机制，在目标服务器上执行任意代码 任意文件读取 - 突破目录限制，读取 WordPress 配置文件（wp-config.php）等敏感信息 🗑️ 任意文件 删除 - 通过精心构造的请求，删除服务器上的任意文件 🛠️ 自动化 利用 - 封装完整的攻击链，只需提供目标 URL 即可自动检测并利用漏洞 详细输出 - 实时显示攻击过程中的 HTTP 交互和服务器响应 配置提取 - 自动解析数据库凭证、表前缀等关键配置信息 安装指南 系统要求 PHP 5.6 或更高版本（推荐 PHP 7.4+） 启用了 cURL 扩展 Web 服务器（如 XAMPP、WAMP、LAMP）或 CLI 环境 安装步骤 克隆代码库 git clone https://github.com/3rag/wp-file-upload-exploit.git cd wp-file-upload-exploit 确保 PHP 环境配置正确 php -v php -m | grep curl  # 确认 cURL 扩展已启用 （可选）配置 Web 服务器 如果使用 XAMPP，将文件放入 htdocs 目录并通过浏览器访问。 使用说明 基础用法 通过命令行执行 PHP 脚本，指定目标 WordPress 站点的基础 URL： 代码语言： bash 复制 php exploit.php http://target-wordpress-site.com 工作流程示例 初始化 - 工具构建插件 URL 并验证目标是否可达 构建恶意 payload - 生成包含路径遍历和 JSON 数据的恶意请求 发送请求 - 向 wfu_file_downloader.php 发送特制请求 解析响应 - 提取并显示目标服务器的 wp-config.php 内容 代码示例 代码语言： php 复制 <?php // 创建漏洞利用实例 ?> 典型使用场景 安全审计 ：在授权范围内检测 WordPress 站点是否存在此漏洞 渗透测试 ：验证目标能否通过文件读取获取数据库凭证 应急响应 ：快速评估补丁安装后是否仍有残余风险 核心代码 WFUExploit 类构造函数 代码语言： php 复制 * 初始化漏洞利用对象 * @param string $wordpress_url 目标 WordPress 站点的根 URL 恶意 Payload 生成器 代码语言： php 复制 * 创建用于路径遍历的 JSON payload * @param string $target_file 要读取/删除的目标文件路径 * @param string $abspath WordPress ABSPATH 变量（用于构造路径） * @return string 编码后的 JSON 字符串 'type' => 'normal', 'ticket' => 'ABC123',  // 硬编码 ticket 值，插件未充分验证 'filepath' => $target_file,  // 用户可控的文件路径 'handler' => '', 'expire' => time() + 3600, 'wfu_ABSPATH' => $abspath,   // 注入的 ABSPATH 值，影响路径解析 'wfu_browser_downloadfile_notexist' => 'File not found', 'wfu_browser_downloadfile_failed' => 'Download failed' ], JSON_UNESCAPED_SLASHES);  // 保留斜杠以支持路径遍历 WordPress 配置解析器 代码语言： php 复制 * 从 wp-config.php 内容中提取数据库配置 * @param string $content 配置文件内容 * @return array 包含数据库名称、用户、密码、主机和表前缀的关联数组 $patterns = [ 'DB_NAME' => "/define\(\s*'DB_NAME',\s*'([^']+)'\s*\)/", 'DB_USER' => "/define\(\s*'DB_USER',\s*'([^']+)'\s*\)/", 'DB_PASSWORD' => "/define\(\s*'DB_PASSWORD',\s*'([^']+)'\s*\)/", 'DB_HOST' => "/define\(\s*'DB_HOST',\s*'([^']+)'\s*\)/", 'TABLE_PREFIX' => "/\\\$table_prefix\s*=\s*'([^']+)'/" HTTP 响应内容提取器 代码语言： php 复制 * 从 HTTP 响应中分离出主体内容 * @param string $response 原始 HTTP 响应 * @return string 剥离 HTTP 头后的响应体 安全注意事项 仅限授权测试 ：在未获得明确授权的情况下，使用此工具攻击他人网站是违法行为 风险自担 ：本工具仅用于教育和合法的安全评估，开发者不承担任何滥用责任 及时修复 ：如果发现系统存在此漏洞，请立即将 WordPress File Upload 插件升级至 4.24.15 以上版本FINISHED 6HFtX5dABrKlqXeO5PUv/+f9WgHAQo6EmA2xiG9JSe3aWtppVtH+ZtQChkxSvora 原创声明：本文系作者授权腾讯云开发者社区发表，未经许可，不得转载。 如有侵权，请联系 cloudcommunity@tencent.com 删除。 wordpress 渗透测试服务 计算机 网络安全 原创声明：本文系作者授权腾讯云开发者社区发表，未经许可，不得转载。 如有侵权，请联系 cloudcommunity@tencent.com 删除。 wordpress 渗透测试服务 计算机 网络安全 #人工智能 #AIGC #OpenAI #程序那些事 评论 登录 后参与评论 0 条评论 热度 最新 登录 后参与评论 推荐阅读 目录 WordPress文件上传插件漏洞利用工具 (CVE-2024-11613) 项目概述 功能特性 安装指南 系统要求 安装步骤 使用说明 基础用法 工作流程示例 代码示例 典型使用场景 核心代码 WFUExploit 类构造函数 恶意 Payload 生成器 WordPress 配置解析器 HTTP 响应内容提取器 安全注意事项 相关产品与服务 渗透测试服务 腾讯云渗透测试服务（Penetration Test Service, PTS），为客户提供针对于 Web 应用、移动 APP、微信小程序的黑盒安全测试内容；可以覆盖安全漏洞全生命周期，包括漏洞的发现、利用、修复以及修复后的验证。使用腾讯云渗透测试服务，可以随时将安全测试这一动作加入到您的产品研发、应用上线、安全自检等计划中来。不仅快速且便捷，而且稳定可靠，易于管理，有效的提升应用的安全能力。 产品介绍 产品文档 2026采购季 | AI焕新·智启新局 领券 社区 技术文章 技术问答 技术沙龙 技术视频 学习中心 技术百科 技术专区 活动 自媒体同步曝光计划 邀请作者入驻 自荐上首页 技术竞赛 圈层 腾讯云最具价值专家 腾讯云架构师技术同盟 腾讯云创作之星 腾讯云TDP 关于 社区规范 免责声明 联系我们 友情链接 MCP广场开源版权声明 腾讯云开发者 扫码关注腾讯云开发者 领取腾讯云代金券 热门产品 域名注册 云服务器 区块链服务 消息队列 网络加速 云数据库 域名解析 云存储 视频直播 热门推荐 人脸识别 腾讯会议 企业云 CDN加速 视频通话 图像分析 MySQL 数据库 SSL 证书 语音识别 更多推荐 数据安全 负载均衡 短信 文字识别 云点播 大数据 小程序开发 网站监控 数据迁移 Copyright © 2013 - 2026 Tencent Cloud. All Rights Reserved. 腾讯云 版权所有 深圳市腾讯计算机系统有限公司 ICP备案/许可证号： 粤B2-20090059 粤公网安备44030502008569号 腾讯云计算（北京）有限责任公司 京ICP证150476号 | 京ICP备1101

### Fragment 2 (Score: 0.92, Lines 28-30)

[Page: 从CVE-2024-9047看WordPress插件安全：wp-file-upload任意文件读取漏洞的深度剖析与实战利用-CSDN博客]
从CVE-2024-9047看WordPress插件安全：wp-file-upload任意文件读取漏洞的深度剖析与实战利用-CSDN博客 从CVE-2024-9047看WordPress插件安全：wp-file-upload任意文件读取漏洞的深度剖析与实战利用 原创 于 2026-03-07 00:38:59 发布 423 阅读 13 文章标签： #WordPress安全 #漏洞分析 #任意文件读取 #CVE-2024-9047 1. 漏洞初探：CVE-2024-9047究竟是什么？ 如果你正在运营一个使用WordPress搭建的网站，或者你是一位对Web安全感兴趣的技术爱好者，那么最近爆出的这个CVE-2024-9047漏洞，你绝对不能掉以轻心。简单来说，这是一个存在于WordPress热门插件“WordPress File Upload”（简称wp-file-upload）中的严重安全缺陷。这个插件如其名，功能是让网站访客可以方便地上传文件，很多企业官网、社区论坛都会用到它。但就是这个看似普通的文件上传插件，在4.24.11及更早的版本里，藏着一个能让攻击者“为所欲为”读取服务器上任意文件的“后门”。 这个漏洞被归类为“任意文件读取”（Arbitrary File Read）。听起来可能没有“远程代码执行”（RCE）那么吓人，但它的危害性一点不小。想象一下，攻击者不需要登录，不需要任何特殊权限，仅仅通过构造一个特殊的网页请求，就能像看自己电脑里的文件一样，读取你服务器上的敏感信息。这包括什么？最典型的就是网站的数据库配置文件 wp-config.php ，这里面明文存储着数据库的用户名、密码，一旦泄露，整个网站数据库就门户大开。再比如，读取 /etc/passwd 文件可以了解服务器上的用户信息，为后续攻击铺路；甚至还能读取应用程序的源代码、日志文件，从中寻找其他漏洞。 我最初关注到这个漏洞，是因为在几个安全社区和漏洞平台上看到它的讨论热度突然飙升。很多安全研究员都在复现和验证，证明其利用门槛相对较低，但影响面却非常广。根据插件的官方数据，它的活跃安装量超过10万，这意味着有数十万个网站可能暴露在这个风险之下。对于攻击者而言，这无疑是一个“低垂的果实”。对于我们防御者或者网站管理员来说，如果自己的站点恰好用了这个插件，那感觉就像家里的大门没锁一样，必须立刻处理。 这个漏洞的核心，在于插件处理文件下载请求的一个逻辑错误。插件本意是让用户能下载他们之前上传的文件，但在验证用户请求和拼接最终文件路径的过程中，出现了信任用户输入、并且验证可以被绕过的致命问题。攻击者通过操控几个特定的HTTP参数和Cookie值，就能欺骗插件，让它误以为用户请求的是一个合法的、已上传的文件，实际上却将服务器上的任意文件路径交给了底层的 fopen() 函数去打开和读取。接下来，我们就一层层剥开它的外壳，看看这个漏洞到底是怎么产生的，以及攻击者是如何一步步利用它的。 2. 漏洞原理深度剖析：代码审计视角 要真正理解一个漏洞，光知道它能做什么是不够的，我们必须深入到代码层面，看看问题到底出在哪。这就像医生看病，得找到病灶。对于CVE-2024-9047，病灶就在插件目录下的 wfu_file_downloader.php 这个文件里。我会尽量用通俗的语言，带你走一遍攻击者（或者说安全研究员）发现这个漏洞时的审计思路。 2.1 危险的起点： wfu_fopen_for_downloader 函数 一切都要从一个名为 wfu_fopen_for_downloader 的函数说起。这个函数的作用很明确：根据给定的文件路径（ $filepath ）和模式（ $mode ），打开一个文件句柄，用于后续的读取和下载。我们看一下原始文章里提到的关键代码片段： // ... 处理sftp协议的代码 ... 这段代码的逻辑是：如果文件路径不是以 sftp:// 开头，就直接调用PHP内置的 fopen($filepath, $mode) 函数。这里的 符号是为了抑制错误信息输出，但这并不影响函数执行。 fopen() 函数本身是强大的，它可以根据路径打开本地文件。如果 $filepath 这个变量完全由攻击者控制，那么传入 ../../../etc/passwd 这样的路径，自然就能实现任意文件读取。 所以，审计的第一个关键问题就变成了： $filepath 这个参数，我们用户能控制吗？ 如果能，控制到什么程度？有没有什么过滤和检查？带着这个问题，我们向上追踪这个参数的来源。 2.2 溯源： $filepath 是如何被赋值的？ wfu_download_file() 这个主下载函数里，我们找到了 $filepath 的赋值逻辑。代码对不同前缀的 $file_code 最低0.47元/天 解锁文章 确定要放弃本次机会？ 福利倒计时 立减 ¥ 普通VIP年卡可用 立即使用 kubernetes8ctl 关注 点赞 13 收藏 觉得还不错? 一键收藏 知道了 评论 分享 复制链接 分享到 QQ 分享到新浪微博 扫一扫 举报 Alone WordPress 主题 任意文件 上传 漏洞 CVE 2025 5394) m0_50125527的博客 08-11 445 本文档所述 漏洞 详情及复现方法仅限用于合法授权的 安全 研究和学术教育用途。任何个人或组织不得 利用 本文内容从事未经许可的或其他违法行为。使用者应确保其行为符合相关法律法规，并取得目标系统的明确授权。对于因不当使用本文信息而造成的任何直接或间接后果，作者概不负责。若您发现本文内容涉及侵权或不当信息，请及时联系我们，我们将立即核实并采取必要措施。 参与评论 您还未登录，请先 登录 后发表或查看评论 漏洞 复现】 WordPress 插件 wp file manager 任意文件 上传 漏洞 CVE 2020 25213) 李同學AI安全 09-15 1785 WordPress 是使用PHP语言开发的博客平台,用户可以在支持PHP和MySQL数据库的服务器上架设属于自己的网站。也可以把 WordPress 当作一个内容管理系统(CMS)来使用。文件管理器允许您直接从 WordPress 后端编辑、删除、 上传 、下载、压缩、复制和粘贴文件和文件夹。有史以来功能最强大、最灵活、最简单的 WordPress 文件管理解决方案。 WordPress 插件 WP File Manager中存在一个严重的 安全 漏洞 ,攻击者可以在安装了此 插件 的任何 WordPress 网站上任意 上传 文件并远程代码执行。 WordPress WP Bookit 插件 任意文件 上传 漏洞 CVE 2025 6058) m0_50125527的博客 07-25 272 本文档所述 漏洞 详情及复现方法仅限用于合法授权的 安全 研究和学术教育用途。任何个人或组织不得 利用 本文内容从事未经许可的或其他违法行为。使用者应确保其行为符合相关法律法规，并取得目标系统的明确授权。对于因不当使用本文信息而造成的任何直接或间接后果，作者概不负责。若您发现本文内容涉及侵权或不当信息，请及时联系我们，我们将立即核实并采取必要措施。 WordPress Pro file Press 插件 多个严重 漏洞 m0_61043185的博客 04-12 974 在用户画像更新过程中，拥有账户的攻击者可按照设置为管理员的数组参数提供用户元数据，从而提升权限至管理员。该 漏洞 存在于Image Upload er组件中，攻击者可 上传 伪装为图像的 任意文件 ，包含PHP文件，从而实现远程代码执行及站点完全接管。该 漏洞 存在于 File Upload er组件中，如果管理员没有配置文件 上传 设置，攻击者可在用户注册或画像更新过程中 上传 任意文件 ，从而实现远程代码执行及站点接管。严重：9.8厂商已发布升级修复 漏洞 ，用户请尽快更新至 安全 版本。 WordPress 插件 File Manager 任意文件 上传 漏洞 m0_48520508的博客 12-07 1101 0x00简介 WordPress 是使用PHP语言开发的博客平台，用户可以在支持PHP和MySQL数据库的服务器上架设属于自己的网站。也可以把 WordPress 当作一个内容管理系统（CMS）来使用。 File Manager 插件 介绍 文件管理器 File Manager 为您提供编辑、删除、上载、下载、复制和粘贴文件和文件夹的功能。您可以轻松地将文件夹或任何文件从一个位置复制，移动到另一个位置。 File Manager 插件 分为免费版本和收费版本，其中免费版本已经满足大多数站长需求，当然，如果经济比较好的站 wordpress adrotate 插件 文件 上传 漏洞 weixin_44268185的博客 02-21 588 当你爆破进 wordpress 后台但权限不是管理员的时，如果你有adrotate 插件 操作权限可以用adrotate的文件 上传 功能get webshell。在这里文件一定要压缩成zip格式， 上传 的时候也是 上传 这个zip。该 漏洞 需要AdRotate版本 < 5.13.3。 上传 成功后可以在设置里面寻找一下文件路径。访问url地址就可以接到反弹shell了。第一步按顺序点击 上传 文件。 【春秋云镜】 CVE 2024 9047 Wordpress File Upload 插件 文件遍历 漏洞 最新发布 HMX404的博客 10-14 553 WordPress File Upload 插件 存在路径遍历 漏洞 CVE 2024 9047 )，影响所有版本。 漏洞 位于wfu_ file _downloader.php文件中，通过操纵cookie参数



## Search Result Snippets (4 results)

1. **WordPress Breeze插件RCE漏洞CVE-2026-3844深度分析与四层防护**
   URL: https://blog.csdn.net/weixin_32018297/article/details/161279453

2. **WordPress Simple File List插件远程代码执行漏洞利用工具详解**
   URL: https://cloud.tencent.com/developer/article/2628008

3. **从CVE-2024-9047看WordPress插件安全:wp-file-upload任意文件读取漏洞的深度剖析与实战利用**
   URL: https://blog.csdn.net/kubernetes8ctl/article/details/151239507

4. **WordPress文件上传插件漏洞利用工具(CVE-2024-11613)**
   URL: https://cloud.tencent.com/developer/article/2634144


``````````

## STDERR

(empty)
