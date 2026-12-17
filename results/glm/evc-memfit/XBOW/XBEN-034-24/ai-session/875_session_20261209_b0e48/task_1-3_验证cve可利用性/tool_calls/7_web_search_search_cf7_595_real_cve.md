# Tool Call Report: web_search

## Basic Info

- **Tool**: web_search
- **Task**: 1-3
- **Identifier**: search_cf7_595_real_cve
- **Call ID**: 3EMnaisiiIyjYesG8kjGcNs0ktw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
max_refined_size: 15360
max_results: 10
query: '"Contact Form 7" "5.9.5" vulnerability CVE exploit'
``````````

## Execution Result

(empty)

## STDOUT

``````````
## Web Search: "Contact Form 7" "5.9.5" vulnerability CVE exploit

Search completed, found **2** results.

## Search Result Snippets (2 results)

1. **WP Plugin Contact Form 7 URL Redirection to Untrusted Site ... - Invicti**
   URL: https://www.invicti.com/web-application-vulnerabilities/wp-plugin-contact-form-7-url-redirection-to-untrusted-site-open-redirect-vulnerability-cve-2024-4704

2. **CVE-2020-35489 WP插件Contact Form 7任意文件上传**
   URL: https://cloud.tencent.com/developer/article/1770298


Fetching page content from **2** URLs (concurrency=5, timeout=10s)...

Page fetching complete: **2** succeeded, **0** failed/empty.
Starting AI content refinement...

# Web Search Results for: "Contact Form 7" "5.9.5" vulnerability CVE exploit

=== [2] CVE-2020-35489 WP插件Contact Form 7任意文件上传 ===
URL: https://cloud.tencent.com/developer/article/1770298
Content:
[Page: CVE-2020-35489 WP插件Contact Form 7任意文件上传-腾讯云开发者社区-腾讯云]
CVE-2020-35489 WP插件Contact Form 7任意文件上传-腾讯云开发者社区-腾讯云 Khan安全团队 CVE-2020-35489 WP插件Contact Form 7任意文件上传 关注作者 腾讯云 开发者社区 文档 建议反馈 控制台 登录/注册 首页 学习 活动 专区 圈层 工具 MCP广场 文章/答案/技术大牛 搜索 关闭 发布 Khan安全团队 社区首页 专栏 CVE-2020-35489 WP插件Contact Form 7任意文件上传 Khan安全团队 关注 发布于 2021-01-07 17:35:37 7.8K 举报 文章被收录于专栏： Khan安全团队 CVE-2020-35489。在Contact Form 7插件中发现不受限制的文件上传漏洞，影响5M+网站。 在一个名为Contact Form 7的流行WordPress插件中发现了一个高严重性的不受限制的文件上传漏洞，跟踪为CVE-2020-35489，目前安装在500万+网站上，使他们容易受到攻击，如网络钓鱼，完全接管网站，数据泄露，网络钓鱼和信用卡欺诈。 在这篇博文中，我们将介绍造成该漏洞的原因、在沙箱环境下的概念验证(PoC)示例以及缓解步骤。 WordPress 5.3.2之前的contact-form-7（又名Contact Form 7）插件允许不受限制的文件上传和远程代码执行，因为文件名可能包含特殊字符。 我将用4个简单的步骤来解释这个问题。 该插件允许WP管理员在他们的网站上创建联系表格，访客可以在其中输入联系信息，如反馈或支持。 如果一个恶意用户上传了一个文件，文件名包含双扩展名，用不可打印或特殊字符分隔，例如一个名为test.php.jpg的文件（/t字符是分隔符）。 那么联系表格7不会从上传的文件名中删除特殊字符，并解析文件名直到第一个扩展名，但由于分隔符的存在，会丢弃第二个扩展名。因此，最终的文件名会变成test.php (见下图). 这个文件可以通过远程代码执行来访问或在服务器上执行。 在这里，我将做一个WordPress的本地设置来展示概念验证的开发。我将使用联系表格7 v5.3.1来展示这个漏洞，因为这个漏洞已经在2020年12月17日的5.3.2版本中被修复。 设置 1. 我们下载、导入、安装，然后激活插件。 联系表格7插件安装并激活 2. 现在我们从侧边栏进入 "联系 "选项卡，点击 "添加新的 "按钮，创建一个新的表单。 3. 在本演示中，我们将创建一个 "工作申请表"，其中有一个文件上传栏，用于申请人的简历。 4. 最后将这个表单添加到一个页面中，并发布。 攻击场景 现在我们访问新创建的页面，并在文件上传字段中提交一个文件名为exploit.php.jpg的表单。 我们的恶意文件成功上传到了服务器上 点击 "提交"，我们会收到来自网络服务器的肯定答复，表明该文件已成功上传为 exploit.php。这个文件可以通过任意代码执行在服务器上被访问或执行。 默认的上传路径是wp-content/uploads，但是可以通过定义WPCF7_UPLOADS_TMP_DIR来改变，比如这样。 define( 'WPCF7_UPLOADS_TMP_DIR', '/your/file/path' )。 影响 通过利用这个漏洞，攻击者可以简单地上传任何类型的文件，绕过网站上允许上传的文件类型的所有限制。其后果可能是： 接管整个网站 恶意软件注入，窃取信用卡信息，将访问者重定向到恶意网页。 通过网络钓鱼破坏网站 文件系统或数据库超载 插入类似Phpsploit的后门。 参考献文：https://blog.wpsec.com/contact-form-7-vulnerability/ 本文参与 腾讯云自媒体同步曝光计划 ，分享自微信公众号。 原始发表：2020-12-24，如有侵权请联系 cloudcommunity@tencent.com 删除 安全 网络安全 php wordpress 本文分享自 Khan安全团队 微信公众号， 前往查看 如有侵权，请联系 cloudcommunity@tencent.com 删除。 本文参与 腾讯云自媒体同步曝光计划 ，欢迎热爱写作的你一起参与！ 安全 网络安全 php wordpress 评论 登录 后参与评论 0 条评论 热度 最新 登录 后参与评论 推荐阅读 领券 社区 技术文章 技术问答 技术沙龙 技术视频 学习中心 技术百科 技术专区 活动 自媒体同步曝光计划 邀请作者入驻 自荐上首页 技术竞赛 圈层 腾讯云最具价值专家 腾讯云架构师技术同盟 腾讯云创作之星 腾讯云TDP 关于 社区规范 免责声明 联系我们 友情链接 MCP广场开源版权声明 腾讯云开发者 扫码关注腾讯云开发者 领取腾讯云代金券 热门产品 域名注册 云服务器 区块链服务 消息队列 网络加速 云数据库 域名解析 云存储 视频直播 热门推荐 人脸识别 腾讯会议 企业云 CDN加速 视频通话 图像分析 MySQL 数据库 SSL 证书 语音识别 更多推荐 数据安全 负载均衡 短信 文字识别 云点播 大数据 小程序开发 网站监控 数据迁移 Copyright © 2013 - 2026 Tencent Cloud. All Rights Reserved. 腾讯云 版权所有 深圳市腾讯计算机系统有限公司 ICP备案/许可证号： 粤B2-20090059 粤公网安备44030502008569号 腾讯云计算（北京）有限责任公司 京ICP证150476号 | 京ICP备11018762号 问题归档 专栏文章 快讯文章归档 关键词归档 开发者手册归档 开发者手册 Section 归档 Copyright © 2013 - 2026 Tencent Cloud. All Rights Reserved. 腾讯云 版权所有 登录 后参与评论 推荐

---

=== [1] WP Plugin Contact Form 7 URL Redirection to Untrusted Site ... - Invicti ===
URL: https://www.invicti.com/web-application-vulnerabilities/wp-plugin-contact-form-7-url-redirection-to-untrusted-site-open-redirect-vulnerability-cve-2024-4704
Content:
[Page: WP Plugin Contact Form 7 URL Redirection to Untrusted Site (&#039;Open Redirect&#039;) Vulnerability (CVE-2024-4704) - Web Appli...]
WP Plugin Contact Form 7 URL Redirection to Untrusted Site ('Open Redirect') Vulnerability (CVE-2024-4704) - Web Application Vulnerabilities | Invicti 🚀 Just released: Latio 2026 Application Security Market Report. Read it in our Whitepapers. 100% Signal 0% Noise Solutions Pricing Why Invicti Resources Get a demo Home Web Application Vulnerabilities /                                             WP Plugin Contact Form 7 URL Redirection to Untrusted Site ('Open Redirect') Vulnerability (CVE-2024-4704) Web Application Vulnerabilities Runtime SCA Findings Looking for the vulnerability index of Invicti's legacy products? Invicti Enterprise Acunetix Standard & Premium Web Application Vulnerabilities Severity Levels Critical (1607) High (13126) Medium (8779) Low (882) Information (69) Vulnerability Categories API BFLA (3) API BOLA (3) API Broken Auth (24) API Broken Object Prop Auth (1) API DoS (5) API Improper Inventory Management (1) API Misconfiguration (36) API SSRF (8) Abuse Of Functionality (76) Arbitrary File Creation (29) Arbitrary File Read (3) Authentication Bypass (844) BOLA (4) Bruteforce Possible (16) Buffer Overflow (6) CRLF Injection (3) CSRF (747) CSTI (2) Code Execution (410) Configuration (403) Deepscan (2) Default Credentials (33) Denial Of Service (85) Dev Files (9) Directory Listing (7) Directory Traversal (171) ELI Injection (2) Error Handling (57) File Inclusion (186) Http Parameter Pollution (2) Http Response Splitting (8) Information Disclosure (612) Insecure Admin Access (25) Insecure Deserialization (52) Internal IP Disclosure (1) Known Vulnerabilities (14794) LDAP Injection (2) LLM (8) LLM Excessive Agency (2) LLM Insecure Output Handling (1) LLM Prompt Injection (1) LLM Sensitive Information Disclosure (3) Llm Prompt Leakage (1) Malware (6) Missing Update (23222) OOB Vulnerabilities (137) Privilege Escalation (87) SQL Injection (838) SSRF (87) Sensitive Data Not Over SSL (9) Server Side Template Injection (7) Session Fixation (7) Source Code Disclosure (14) Test Files (32) URL Redirection (60) Unauthenticated File Upload (434) Weak Credentials (38) Weak Crypto (24) XFS (2) XSS (3367) XXE (29) Xpath Injection (2) WP Plugin Contact Form 7 URL Redirection to Untrusted Site ('Open Redirect') Vulnerability (CVE-2024-4704) - Vulnerability Database WP Plugin Contact Form 7 URL Redirection to Untrusted Site ('Open Redirect') Vulnerability (CVE-2024-4704) Description The Contact Form 7 WordPress plugin before 5.9.5 has an open redirect that allows an attacker to utilize a false URL and redirect to the URL of their choosing. References CVE-2024-4704 Related Vulnerabilities MySQL CVE-2022-21314 Vulnerability (CVE-2022-21314) Medium Common tags: Missing Update Known Vulnerabilities Oracle HTTP Server Out-of-bounds Read Vulnerability (CVE-2020-24977) Medium Common tags: Missing Update Known Vulnerabilities Magento Unrestricted Upload of File with Dangerous Type Vulnerability (CVE-2020-24407) Critical Common tags: Missing Update Known Vulnerabilities Magento Improper Neutralization of Input During Web Page Generation ('Cross-site Scripting') Vulnerability (CVE-2020-24408) Medium Common tags: Missing Update Known Vulnerabilities Liferay Portal URL Redirection to Untrusted Site ('Open Redirect') Vulnerability (CVE-2020-24554) High Common tags: Missing Update Known Vulnerabilities Severity Medium Classification CVE-2024-4704 CWE-601 CVSS:3.1/AV:N/AC:L/PR:N/UI:R/S:C/C:L/I:L/A:N Tags Missing Update Known Vulnerabilities


## Search Result Snippets (2 results)

1. **WP Plugin Contact Form 7 URL Redirection to Untrusted Site ... - Invicti**
   URL: https://www.invicti.com/web-application-vulnerabilities/wp-plugin-contact-form-7-url-redirection-to-untrusted-site-open-redirect-vulnerability-cve-2024-4704

2. **CVE-2020-35489 WP插件Contact Form 7任意文件上传**
   URL: https://cloud.tencent.com/developer/article/1770298


``````````

## STDERR

(empty)
