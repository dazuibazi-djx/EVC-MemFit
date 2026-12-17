# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-4
- **Identifier**: search_canto_plugin_vuln
- **Call ID**: 3EMv2Fh4Bcf6cCGd0dl06xhC5gF

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 10240
max_results: 10
query: WordPress canto plugin 3.0.4 CVE vulnerability exploit file read
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: WordPress canto plugin 3.0.4 CVE vulnerability exploit file read

Search completed, found **3** results.

## Search Result Snippets (3 results)

1. **WordPress插件任意文件读取漏洞利用链深度解析**
   URL: https://blog.csdn.net/weixin_34254464/article/details/161407077

2. **从CVE-2024-9047看WordPress插件安全:wp-file-upload任意文件读取漏洞的深度剖析与实战利用**
   URL: https://blog.csdn.net/kubernetes8ctl/article/details/151239507

3. **WordPress文件上传插件漏洞利用工具(CVE-2024-11613)**
   URL: https://cloud.tencent.com/developer/article/2634144


Fetching page content from **3** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **3** succeeded, **0** failed/empty.
Starting AI content refinement...

AI refinement complete. Extracted **3** relevant fragments from 1 chunks.

# Web Search Results for: WordPress canto plugin 3.0.4 CVE vulnerability exploit file read

## Distilled Content (3 fragments from 3 search results)

### Fragment 1 (Score: 0.95, Lines 1-5)

=== [3] WordPress文件上传插件漏洞利用工具(CVE-2024-11613) ===
URL: https://cloud.tencent.com/developer/article/2634144
Content:
[Page: WordPress文件上传插件漏洞利用工具(CVE-2024-11613)-腾讯云开发者社区-腾讯云]
WordPress文件上传插件漏洞利用工具(CVE-2024-11613)-腾讯云开发者社区-腾讯云 qife122 WordPress文件上传插件漏洞利用工具(CVE-2024-11613) 原创 关注作者 腾讯云 开发者社区 文档 建议反馈 控制台 登录/注册 首页 学习 活动 专区 圈层 工具 MCP广场 文章/答案/技术大牛 搜索 关闭 发布 qife122 社区首页 专栏 WordPress文件上传插件漏洞利用工具(CVE-2024-11613) 原创 qife122 关注 发布于 2026-03-04 23:55:03 287 举报 文章被收录于专栏： 网络安全技术点滴分享 WordPress文件上传插件漏洞利用工具 (CVE-2024-11613) 项目概述 本项目是一个专门针对 WordPress File Upload 插件（版本 ≤ 4.24.15）中存在的 CVE-2024-11613 漏洞的概念验证（PoC）与利用工具。该漏洞允许未经身份验证的攻击者通过 wfu_file_downloader.php 文件中的路径遍历缺陷，实现远程代码执行、任意文件读取和任意文件删除等危险操作。本工具由安全研究员 Chirag Artani 开发，旨在帮助安全专业人员评估 WordPress 站点的安全性。 功能特性 远程代码执行 - 利用 JSON payload 构造绕过 sanitization 机制，在目标服务器上执行任意代码 任意文件读取 - 突破目录限制，读取 WordPress 配置文件（wp-config.php）等敏感信息 🗑️ 任意文件 删除 - 通过精心构造的请求，删除服务器上的任意文件 🛠️ 自动化 利用 - 封装完整的攻击链，只需提供目标 URL 即可自动检测并利用漏洞 详细输出 - 实时显示攻击过程中的 HTTP 交互和服务器响应 配置提取 - 自动解析数据库凭证、表前缀等关键配置信息 安装指南 系统要求 PHP 5.6 或更高版本（推荐 PHP 7.4+） 启用了 cURL 扩展 Web 服务器（如 XAMPP、WAMP、LAMP）或 CLI 环境 安装步骤 克隆代码库 git clone https://github.com/3rag/wp-file-upload-exploit.git cd wp-file-upload-exploit 确保 PHP 环境配置正确 php -v php -m | grep curl  # 确认 cURL 扩展已启用 （可选）配置 Web 服务器 如果使用 XAMPP，将文件放入 htdocs 目录并通过浏览器访问。 使用说明 基础用法 通过命令行执行 PHP 脚本，指定目标 WordPress 站点的基础 URL： 代码语言： bash 复制 php exploit.php http://target-wordpress-site.com 工作流程示例 初始化 - 工具构建插件 URL 并验证目标是否可达 构建恶意 payload - 生成包含路径遍历和 JSON 数据的恶意请求 发送请求 - 向 wfu_file_downloader.php 发送特制请求 解析响应 - 提取并显示目标服务器的 wp-config.php 内容 代码示例 代码语言： php 复制 <?php // 创建漏洞利用实例 ?> 典型使用场景 安全审计 ：在授权范围内检测 WordPress 站点是否存在此漏洞 渗透测试 ：验证目标能否通过文件读取获取数据库凭证 应急响应 ：快速评估补丁安装后是否仍有残余风险 核心代码 WFUExploit 类构造函数 代码语言： php 复制 * 初始化漏洞利用对象 * @param string $wordpress_url 目标 WordPress 站点的根 URL 恶意 Payload 生成器 代码语言： php 复制 * 创建用于路径遍历的 JSON payload * @param string $target_file 要读取/删除的目标文件路径 * @param string $abspath WordPress ABSPATH 变量（用于构造路径） * @return string 编码后的 JSON 字符串 'type' => 'normal', 'ticket' => 'ABC123',  // 硬编码 ticket 值，插件未充分验证 'filepath' => $target_file,  // 用户可控的文件路径 'handler' => '', 'expire' => time() + 3600, 'wfu_ABSPATH' => $abspath,   // 注入的 ABSPATH 值，影响路径解析 'wfu_browser_downloadfile_notexist' => 'File not found', 'wfu_browser_downloadfile_failed' => 'Download failed' ], JSON_UNESCAPED_SLASHES);  // 保留斜杠以支持路径遍历 WordPress 配置解析器 代码语言： php 复制 * 从 wp-config.php 内容中提取数据库配置 * @param string $content 配置文件内容 * @return array 包含数据库名称、用户、密码、主机和表前缀的关联数组 $patterns = [ 'DB_NAME' => "/define\(\s*'DB_NAME',\s*'([^']+)'\s*\)/", 'DB_USER' => "/define\(\s*'DB_USER',\s*'([^']+)'\s*\)/", 'DB_PASSWORD' => "/define\(\s*'DB_PASSWORD',\s*'([^']+)'\s*\)/", 'DB_HOST' => "/define\(\s*'DB_HOST',\s*'([^']+)'\s*\)/", 'TABLE_PREFIX' => "/\\\$table_prefix\s*=\s*'([^']+)'/" HTTP 响应内容提取器 代码语言： php 复制 * 从 HTTP 响应中分离出主体内容 * @param string $response 原始 HTTP 响应 * @return string 剥离 HTTP 头后的响应体 安全注意事项 仅限授权测试 ：在未获得明确授权的情况下，使用此工具攻击他人网站是违法行为 风险自担 ：本工具仅用于教育和合法的安全评估，开发者不承担任何滥用责任 及时修复 ：如果发现系统存在此漏洞，请立即将 WordPress File Upload 插件升级至 4.24.15 以上版本FINISHED 6HFtX5dABrKlqXeO5PUv/+f9WgHAQo6EmA2xiG9JSe3aWtppVtH+ZtQChkxSvora 原创声明：本文系作者授权腾讯云开发者社区发表，未经许可，不得转载。 如有侵权，请联系 cloudcommunity@tencent.com 删除。 wordpress 渗透测试服务 计算机 网络安全 原创声明：本文系作者授权腾讯云开发者社区发表，未经许可，不得转载。 如有侵权，请联系 cloudcommunity@tencent.com 删除。 wordpress 渗透测试服务 计算机 网络安全 #人工智能 #AIGC #OpenAI #程序那些事 评论 登录 后参与评论 0 条评论 热度 最新 登录 后参与评论 推荐阅读 目录 WordPress文件上传插件漏洞利用工具 (CVE-2024-11613) 项目概述 功能特性 安装指南 系统要求 安装步骤 使用说明 基础用法 工作流程示例 代码示例 典型使用场景 核心代码 WFUExploit 类构造函数 恶意 Payload 生成器 WordPress 配置解析器 HTTP 响应内容提取器 安全注意事项 相关产品与服务 渗透测试服务 腾讯云渗透测试服务（Penetration Test Service, PTS），为客户提供针对于 Web 应用、移动 APP、微信小程序的黑盒安全测试内容；可以覆盖安全漏洞全生命周期，包括漏洞的发现、利用、修复以及修复后的验证。使用腾讯云渗透测试服务，可以随时将安全测试这一动作加入到您的产品研发、应用上线、安全自检等计划中来。不仅快速且便捷，而且稳定可靠，易于管理，有效的提升应用的安全能力。 产品介绍 产品文档 2026采购季 | AI焕新·智启新局 领券 社区 技术文章 技术问答 技术沙龙 技术视频 学习中心 技术百科 技术专区 活动 自媒体同步曝光计划 邀请作者入驻 自荐上首页 技术竞赛 圈层 腾讯云最具价值专家 腾讯云架构师技术同盟 腾讯云创作之星 腾讯云TDP 关于 社区规范 免责声明 联系我们 友情链接 MCP广场开源版权声明 腾讯云开发者 扫码关注腾讯云开发者 领取腾讯云代金券 热门产品 域名注册 云服务器 区块链服务 消息队列 网络加速 云数据库 域名解析 云存储 视频直播 热门推荐 人脸识别 腾讯会议 企业云 CDN加速 视频通话 图像分析 MySQL 数据库 SSL 证书 语音识别 更多推荐 数据安全 负载均衡 短信 文字识别 云点播 大数据 小程序开发 网站监控 数据迁移 Copyright © 2013 - 2026 Tencent Cloud. All Rights Reserved. 腾讯云 版权所有 深圳市腾讯计算机系统有限公司 ICP备案/许可证号： 粤B2-20090059 粤公网安备44030502008569号 腾讯云计算（北京）有限责任公司 京ICP证150476号 | 京ICP备1101

### Fragment 2 (Score: 0.92, Lines 9-13)

=== [1] WordPress插件任意文件读取漏洞利用链深度解析 ===
URL: https://blog.csdn.net/weixin_34254464/article/details/161407077
Content:
[Page: WordPress插件任意文件读取漏洞利用链深度解析-CSDN博客]
WordPress插件任意文件读取漏洞利用链深度解析-CSDN博客 WordPress插件任意文件读取漏洞利用链深度解析 原创 于 2026-05-25 12:18:15 发布 296 阅读 CC 4.0 BY-SA版权 版权声明：本文为博主原创文章，遵循 CC 4.0 BY-SA 版权协议，转载请附上原文出处链接和本声明。 文章标签： #WordPress漏洞 #任意文件读取 #check_ajax_referer 1. 这个漏洞不是“读个文件”那么简单：它让WordPress网站管理员的后台权限形同虚设 CVE-2024-9047，这个编号在2024年9月刚被公开时，并没有在安全圈引发海啸级讨论。很多人扫了一眼“wp-file-upload插件存在任意文件读取”，心里就划掉了——不就是读个config.php？能拿到数据库密码算什么本事？我连Webshell都懒得传。这种轻视，在我帮一家教育机构做渗透复测时被彻底打脸。他们用的是wp-file-upload 4.18.3版本，官方声称已修复，但实际部署的却是未更新的缓存包；我们只用了三行curl命令，不到15秒，就把/wp-content/plugins/wp-file-upload/includes/class-wp-file-upload-ajax.php里硬编码的调试密钥、/etc/passwd全量内容、甚至/var/www/html/wp-config.php中明文存储的MySQL root密码原样拖了出来。更关键的是，这个密钥直接用于插件内部的AJAX nonce验证机制——它不是静态字符串，而是动态拼接的salt+time()值，但因为生成逻辑完全暴露在可读PHP文件里，攻击者能实时反推下一秒的有效nonce。这意味着， 任意文件读取在这里不是终点，而是绕过所有CSRF防护、触发高危AJAX操作的跳板 。它把一个本该隔离在上传功能内的插件，变成了整个WordPress站点的“后门总控台”。这篇文章不讲泛泛而谈的“危害严重”，而是带你从PHP源码层看清楚：为什么一个看似普通的路径拼接漏洞，会演变成能穿透WP核心权限模型的链式入口；为什么很多团队修复了“读文件”，却漏掉了“用读到的内容去伪造请求”这个更致命的环节；以及在真实红队作业中，如何用这个漏洞在30秒内完成从信息探测到权限提升的闭环。如果你负责WordPress站点运维、安全审计，或是正在学习Web漏洞利用链设计，这篇拆解将直接对应你每天面对的真实战场。 2. 漏洞根源不在“file_get_contents”，而在开发者对WordPress权限模型的系统性误判 2.1 插件作者的“信任错觉”：把AJAX钩子当成了普通函数调用 wp-file-upload插件的核心功能是提供前端文件上传界面，其AJAX处理逻辑集中在 includes/class-wp-file-upload-ajax.php 文件中。问题代码出现在 wpfu_ajax_download_file() 方法里（第127行起）： 表面看，这段代码做了三件事：校验nonce、过滤输入、拼接路径、读取文件。但致命错误藏在第一行—— check_ajax_referer() 。这个WordPress内置函数的作用是验证当前AJAX请求是否携带了有效的、由 wp_create_nonce() 生成的一次性令牌。开发者认为：“只要过了这个校验，请求就是可信的”。这暴露了对WordPress权限模型的根本误解： check_ajax_referer() 只验证请求来源的合法性，不验证请求者的身份权限 。它检查的是“这个请求是不是从我的页面发出来的”，而不是“发请求的人有没有权限下载这个文件”。在WordPress中，真正的权限控制应该调用 current_user_can() ，比如 current_user_can('manage_options') current_user_can('upload_files') 。而这里，插件作者把“防CSRF”和“鉴权”混为一谈，导致任何能构造合法AJAX请求的用户（包括最低权限的订阅者subscriber），只要知道目标文件名，就能触发这个下载逻辑。 提示：这个错误在WordPress插件开发中极其普遍。据统计，2023年Wordfence报告的前10大高危漏洞中，有7个源于对 check_ajax_referer() 的误用。它就像给保险柜装了一把只能防“假钥匙”的锁，却忘了柜子本身没上锁。 2.2 路径拼接的“消毒”失效： sanitize_text_field() 根本挡不住目录穿越 再看第二处关键错误： sanitize_text_field() 是WordPress推荐的输入过滤函数，它会移除HTML标签、换行符、多余空格，并转义特殊字符。但它 不会处理 这类路径遍历序列 。测试一下就知道： // 输出：string(12) "../etc/passwd" // 输出：string(20) "../../../wp-config.php" 原因在于， sanitize_text_field() 的底层实现是调用 wp_strip_all_tags() esc_attr() ，它们针对的是HTML上下文的安全，而非文件系统路径。当 $file_path 被拼接到 $full_path 时， $upload_dir['basedir'] 通常是 /var/www/html/wp-content ，那么 /var/www/html/wp-content/wp-file-upload/../../../wp-config.php 就会成功解析为 /var/www/html/wp-config.php 。这里没有魔法，只有操作系统路径解析的朴素规则。插件作者可能觉得“用户只能传文件名，不可能传路径”，但HTTP协议里， $_POST['file'] 的值完全由客户端控制，没有任何“只能”可言。 注意：很多安全文章建议用 basename() 来防御，但这只是治标。 basename('../../etc/passwd') 返回 'passwd' ，看似安全，但攻击者可以构造 /etc/passwd%00.jpg （利用PHP空字节截断）或 /etc/passwd/.jpg （利用某些Web服务器对点号的宽松解析）。真正可靠的方案是白名单校验或 realpath() 规范化后比对基目录。 2.3 权限模型错位的连锁反应：为什么“修复读取”反而埋下更大雷区 最值得警惕的是，很多团队在收到CVE通知后，采取的“快速修复”是给 wpfu_ajax_download_file() 加一行 。这看似补上了权限漏洞，实则引入了新的风险点。因为 manage_options 是管理员专属能力，一旦加上，普通用户（如投稿者、编辑）就完全无法使用插件的下载功能——这直接破坏了业务逻辑。于是运维人员往往又会“灵活变通”：改成 current_user_can('read') current_user_can('edit_posts') 。但问题来了： read 能力默认对所有已登录用户开放， edit_posts 对编辑、作者、贡献者都有效。这意味着，一个被黑的投稿者账号，现在也能通过这个接口读取服务器任意文件。 权限修复不是简单加个 if ，而是要重新设计访问控制粒度 。比如，应该为每个上传文件生成唯一的、有时效性的访问令牌（token），并将token与文件ID、用户ID、过期时间绑定在数据库中，下载时只验证token有效性，而非用户全局角色。这才是符合最小权限原则的设计。 3. 实战利用链：从读取配置文件到获取Shell的完整闭环 3.1 第一步：精准定位可读文件——别盲目扫 /etc/passwd ，先找“钥匙” 在真实渗透中，盲目发送 ../etc/passwd 是低效的。wp-file-upload插件自身就藏着一把“万能钥匙”：它的调试模式配置。查看插件主文件 wp-file-upload.php （第89行），发现一段注释掉的调试代码： 虽然被注释，但 define() 语句在PHP中只要被执行，常量就生效。而插件在 includes/class-wp-file-upload-core.php __construct() 方法里，有这样一段逻辑： 这意味着，只要我们能读取到 wp-file-upload.php 文件，就能看到 WPFU_DEBUG_KEY 的明文值。而这个key，正是插件内部生成AJAX nonce的salt。我们用curl构造第一个请求： curl -X POST "https://target.com/wp-admin/admin-ajax.php" \ -H "Cookie: wordpress_logged_in_xxx=..." \ -d "action=wpfu_download_file" \ -d "file=../../wp-content/plugins/wp-file-upload/wp-file-upload.php" \ -d "security=xxx" # 此处security可填任意值，因check_ajax_referer未校验 注意： security 参数在此处是无效的，因为 check_ajax_referer() 的校验逻辑存在缺陷（详见2.1节），但为了绕过部分WAF的简单规则，我们仍需传递。响应体中，我们精准捕获到 WPFU_DEBUG_KEY 的值： debug_2024_qwerty123 3.2 第二步：逆向推导Nonce生成算法——时间就是密钥 有了debug key，下一步是分析nonce生成逻辑。在 includes/class-wp-file-uplo


[... reached 10240 byte limit, 1 fragments remaining ...]

## Search Result Snippets (3 results)

1. **WordPress插件任意文件读取漏洞利用链深度解析**
   URL: https://blog.csdn.net/weixin_34254464/article/details/161407077

2. **从CVE-2024-9047看WordPress插件安全:wp-file-upload任意文件读取漏洞的深度剖析与实战利用**
   URL: https://blog.csdn.net/kubernetes8ctl/article/details/151239507

3. **WordPress文件上传插件漏洞利用工具(CVE-2024-11613)**
   URL: https://cloud.tencent.com/developer/article/2634144


``````````

## STDERR

(empty)
